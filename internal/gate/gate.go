// Package gate decides whether a phase may be closed. Mechanical checks run
// here; judgement checks are attested by the agent and recorded in the state.
package gate

import (
	"encoding/json"
	"fmt"
	"sort"

	"assistantengineer"
	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/state"
)

type Item struct {
	ID   string `json:"id"`
	Kind string `json:"kind"` // auto | agent
	Text string `json:"text"`
}

type Checklist struct {
	Phase string `json:"phase"`
	Title string `json:"title"`
	Items []Item `json:"items"`
}

type ItemResult struct {
	Item
	Status string `json:"status"` // pass | fail | pending
	Detail string `json:"detail,omitempty"`
}

type Report struct {
	Phase   string         `json:"phase"`
	Passed  bool           `json:"passed"`
	Items   []ItemResult   `json:"items"`
	Issues  []reqdoc.Issue `json:"issues,omitempty"`
	Message string         `json:"message"`
}

// LoadChecklist returns the embedded checklist of a phase.
func LoadChecklist(phase string) (*Checklist, error) {
	b, err := assistantengineer.Checklists.ReadFile("checklists/" + phase + ".json")
	if err != nil {
		return nil, fmt.Errorf("no checklist for phase %q", phase)
	}
	var c Checklist
	return &c, json.Unmarshal(b, &c)
}

// Check evaluates the checklist of a phase for a project.
func Check(project string, s *state.State, phase string) (*Report, error) {
	cl, err := LoadChecklist(phase)
	if err != nil {
		return nil, err
	}
	set, err := reqdoc.Load(project, s.ExtraPending)
	if err != nil {
		return nil, err
	}
	issues := reqdoc.Lint(set, phase, reqdoc.OptionsFor(phase))
	rep := &Report{Phase: phase}
	ps := s.Phases[phase]
	for _, it := range cl.Items {
		r := ItemResult{Item: it, Status: "pending"}
		if it.Kind == "auto" {
			r.Status, r.Detail = auto(it.ID, project, s, set, phase, issues)
		} else if ps != nil {
			if a, ok := ps.Attestations[it.ID]; ok {
				r.Status, r.Detail = a.Result, a.Note
				if a.Result != "pass" && a.Result != "fail" {
					r.Status = "pending"
				}
			}
		}
		rep.Items = append(rep.Items, r)
	}
	rep.Passed = true
	failing := 0
	for _, r := range rep.Items {
		if r.Status != "pass" {
			rep.Passed = false
			failing++
		}
	}
	rep.Issues = issues
	if rep.Passed {
		rep.Message = "All checks pass. Ask the user to review the document and approve it."
	} else {
		rep.Message = fmt.Sprintf("%d check(s) do not pass yet. Ask targeted follow-up questions, revise the document and check again. The next phase stays locked.", failing)
	}
	return rep, nil
}

func auto(id, project string, s *state.State, set *reqdoc.Set, phase string, issues []reqdoc.Issue) (string, string) {
	pass := func() (string, string) { return "pass", "" }
	fail := func(f string, a ...any) (string, string) { return "fail", fmt.Sprintf(f, a...) }
	switch id {
	case "document-clean":
		if n := reqdoc.Errors(issues); n > 0 {
			return fail("%d blocking issue(s); see the issues list", n)
		}
		return pass()
	case "upstream-covered":
		for _, i := range reqdoc.Coverage(set) {
			// only the level directly above this phase matters here
			if reqdoc.LevelOf(i.ID) == levelOf(phase)-1 {
				return fail("%s is not covered by any requirement in this document", i.ID)
			}
		}
		return pass()
	case "size-confirmed":
		if s.Size == "" || !s.SizeConfirmed {
			return fail("size not classified and confirmed yet")
		}
		return pass()
	case "question-budget":
		if s.Size == "" {
			return fail("size unknown")
		}
		if s.Asked(phase) > state.Budget(s.Size) {
			return fail("%d questions asked, budget is %d", s.Asked(phase), state.Budget(s.Size))
		}
		return pass()
	case "delegations-resolved":
		if ids := s.UnresolvedDelegations(); len(ids) > 0 {
			sort.Strings(ids)
			return fail("delegated without a chosen value: %v", ids)
		}
		return pass()
	}
	return "fail", "unknown automatic check"
}

func levelOf(phase string) int {
	for i, l := range reqdoc.Levels {
		if l.Phase == phase {
			return i
		}
	}
	return 0
}

// Attest records the agent's verdict on a judgement item.
func Attest(s *state.State, phase, item, result, note string) error {
	cl, err := LoadChecklist(phase)
	if err != nil {
		return err
	}
	found := false
	for _, it := range cl.Items {
		if it.ID == item {
			if it.Kind != "agent" {
				return fmt.Errorf("%s is checked automatically and cannot be attested", item)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("unknown checklist item %q for phase %s", item, phase)
	}
	if result != "pass" && result != "fail" {
		return fmt.Errorf("result must be pass or fail")
	}
	if result == "pass" && note == "" {
		return fmt.Errorf("add a short note saying what you checked")
	}
	ps := s.Phases[phase]
	if ps.Attestations == nil {
		ps.Attestations = map[string]state.Attestation{}
	}
	ps.Attestations[item] = state.Attestation{Result: result, Note: note, At: state.Now()}
	// any new verdict invalidates a previous request for approval
	if ps.Status == state.StatusAwaitingApproval {
		ps.Status = state.StatusOpen
	}
	return nil
}

// RequestApproval marks the phase as waiting for the user. Needs a passing gate.
func RequestApproval(project string, s *state.State, phase string) (*Report, error) {
	rep, err := Check(project, s, phase)
	if err != nil {
		return nil, err
	}
	ps := s.Phases[phase]
	ps.GateCheckedAt = state.Now()
	ps.GatePassed = rep.Passed
	if !rep.Passed {
		return rep, fmt.Errorf("the checklist of %s does not pass", phase)
	}
	if ps.Status == state.StatusLocked {
		return rep, fmt.Errorf("phase %s is locked", phase)
	}
	ps.Status = state.StatusAwaitingApproval
	ps.ApprovalAsked = state.Now()
	return rep, nil
}

// Approve records the user's explicit approval and unlocks the next phase.
// quote must be the user's own words.
func Approve(project string, s *state.State, phase, quote string) error {
	ps := s.Phases[phase]
	if ps == nil {
		return fmt.Errorf("unknown phase %q", phase)
	}
	if ps.Status != state.StatusAwaitingApproval {
		return fmt.Errorf("phase %s is %s; request approval first (the checklist must pass)", phase, ps.Status)
	}
	if len(quote) < 2 {
		return fmt.Errorf("record the user's own words approving the phase with --quote")
	}
	// the checklist must still pass at the moment of approval
	rep, err := Check(project, s, phase)
	if err != nil {
		return err
	}
	if !rep.Passed {
		ps.Status = state.StatusOpen
		return fmt.Errorf("the checklist no longer passes; phase reopened")
	}
	ps.Status = state.StatusApproved
	ps.ApprovedAt = state.Now()
	ps.ApprovalQuote = quote
	for i, p := range state.DocPhases {
		if p == phase {
			if i+1 < len(state.DocPhases) {
				return s.OpenPhase(state.DocPhases[i+1])
			}
			s.Phase = "build"
		}
	}
	return nil
}
