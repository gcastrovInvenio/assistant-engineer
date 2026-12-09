package cli

import (
	"assistantengineer/internal/readme"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"assistantengineer"
	"assistantengineer/internal/board"
	"assistantengineer/internal/doctor"
	"assistantengineer/internal/gate"
	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/security"
	"assistantengineer/internal/state"
	"assistantengineer/internal/ui"
)

func phaseOnly(args []string, usageText string) (string, []string, error) {
	if len(args) < 1 {
		return "", nil, usage("%s", usageText)
	}
	p, err := phaseArg(args[0])
	return p, args[1:], err
}

// asRefusal turns the gate's refusals into exit 5 with their reason.
func asRefusal(err error) error {
	var r *gate.Refusal
	if errors.As(err, &r) {
		return refuse(r.Reason, "%s", r.Msg)
	}
	return err
}

// cmdCheck runs the checklist of a phase and records whether it passed (SwR-010, SwR-011).
func cmdCheck(a *App, args []string) (any, int, error) {
	phase, _, err := phaseOnly(args, "usage: check <brs|strs|syrs|srs>")
	if err != nil {
		return nil, 0, err
	}
	var rep *gate.Report
	_, err = state.Update(a.Project, func(s *state.State) error {
		var e error
		if rep, e = gate.Check(a.Project, s, phase); e != nil {
			return e
		}
		ps := s.Phases[phase]
		ps.GatePassed, ps.GateCheckedAt = rep.Passed, state.Now()
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return rep, 0, nil
}

func cmdAttest(a *App, args []string) (any, int, error) {
	fs := newFlags("attest")
	note := fs.String("note", "", "what you checked")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	if len(pos) != 3 {
		return nil, 0, usage("usage: attest <phase> <item> pass|fail|skipped --note \"...\"")
	}
	phase, err := phaseArg(pos[0])
	if err != nil {
		return nil, 0, err
	}
	_, err = state.Update(a.Project, func(s *state.State) error {
		if e := gate.Attest(s, phase, pos[1], pos[2], *note); e != nil {
			return usage("%v", e)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"attested": pos[1], "result": pos[2]}, 0, nil
}

// cmdRequest records that the agent asked the user to review and approve (SwR-013).
func cmdRequest(a *App, args []string) (any, int, error) {
	phase, _, err := phaseOnly(args, "usage: request <brs|strs|syrs|srs>")
	if err != nil {
		return nil, 0, err
	}
	var rep *gate.Report
	var gerr error
	_, err = state.Update(a.Project, func(s *state.State) error {
		rep, gerr = gate.RequestApproval(a.Project, s, phase)
		return nil // a failed gate is still recorded so the state shows it
	})
	if err != nil {
		return nil, 0, err
	}
	if gerr != nil {
		return nil, 0, refuse("checklist-not-passed", "%v", gerr).with("report", rep)
	}
	return map[string]any{"status": state.StatusAwaitingApproval, "next": "Ask the user to open requirements/" + docName(phase) + ".md (or the exported file), read it and say whether they approve it or want changes. Do not approve on their behalf.", "report": rep}, 0, nil
}

func cmdApprove(a *App, args []string) (any, int, error) {
	fs := newFlags("approve")
	quote := fs.String("quote", "", "the user's own words approving the phase")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	if len(pos) != 1 {
		return nil, 0, usage("usage: approve <phase> --quote \"...\"")
	}
	phase, err := phaseArg(pos[0])
	if err != nil {
		return nil, 0, err
	}
	s, err := state.Update(a.Project, func(s *state.State) error { return asRefusal(gate.Approve(a.Project, s, phase, *quote)) })
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"approved": phase, "currentPhase": s.Phase}, 0, nil
}

type reqView struct {
	ID         string   `json:"id"`
	Priority   string   `json:"priority"`
	Text       string   `json:"text"`
	Trace      []string `json:"trace,omitempty"`
	Acceptance []string `json:"acceptance,omitempty"`
}

func reqViews(set *reqdoc.Set, phase string) []reqView {
	out := []reqView{}
	if d := set.Docs[phase]; d != nil {
		for _, r := range d.Reqs {
			out = append(out, reqView{r.ID, r.Priority, r.Text, r.Trace, r.Acceptance})
		}
	}
	return out
}

// cmdGenerate prepares the SyRS or the SRS: no interview, only the template and
// the requirements of the level above (SwR-029).
func cmdGenerate(a *App, args []string) (any, int, error) {
	if len(args) != 1 || (args[0] != "syrs" && args[0] != "srs") {
		return nil, 0, usage("usage: generate syrs|srs")
	}
	phase := args[0]
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil {
		return nil, 0, err
	}
	prev := state.DocPhases[indexOf(state.DocPhases, phase)-1]
	if s.Phases[prev].Status != state.StatusApproved {
		return nil, 0, refuse("phase-locked", "%s is not approved yet, so %s cannot be generated (no phase can be skipped).", docName(prev), docName(phase))
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, 0, err
	}
	tpl, err := assistantengineer.Templates.ReadFile("templates/" + docName(phase) + ".md")
	if err != nil {
		return nil, 0, err
	}
	up := map[string]any{}
	for _, p := range state.DocPhases[:indexOf(state.DocPhases, phase)] {
		up[p] = reqViews(set, p)
	}
	return map[string]any{"phase": phase, "questions": []string{}, "template": string(tpl), "upstream": up,
		"decisions": s.Decisions, "assumptions": assumptionList(s),
		"next": "Write requirements/" + docName(phase) + ".md in the user's language from the upstream requirements. Do not interview the user. Record each default you pick with `decision add`. Then `check " + phase + "`, attest the judgement items, `request " + phase + "` and ask whether the user reviewed it and approves."}, 0, nil
}

func indexOf(l []string, s string) int {
	for i, x := range l {
		if x == s {
			return i
		}
	}
	return -1
}

func assumptionList(s *state.State) []map[string]any {
	out := []map[string]any{}
	for _, x := range s.Answers {
		if x.Source == state.SourceAssumption || x.Source == state.SourceDelegated {
			out = append(out, map[string]any{"id": x.ID, "phase": x.Phase, "question": x.Question, "value": x.Value, "source": x.Source})
		}
	}
	return out
}

// cmdDecision handles `decision add`: a choice explained in plain words (SwR-030).
func cmdDecision(a *App, args []string) (any, int, error) {
	if len(args) == 0 || args[0] != "add" {
		return nil, 0, usage("usage: decision add --description \"...\" --options '[{\"name\":\"..\",\"outcome\":\"..\"}]' --chosen NAME --reason \"...\"")
	}
	fs := newFlags("decision add")
	desc := fs.String("description", "", "the decision in plain words")
	opts := fs.String("options", "", "JSON list of {name, outcome}")
	chosen := fs.String("chosen", "", "name of the chosen option")
	reason := fs.String("reason", "", "why it was chosen")
	phase := fs.String("phase", "", "phase where it was made")
	topic := fs.String("topic", "", "what it is about, for example lint")
	if _, err := parseFlags(fs, args[1:]); err != nil {
		return nil, 0, err
	}
	var options []state.DecisionOption
	if err := json.Unmarshal([]byte(*opts), &options); err != nil || len(options) < 2 {
		return nil, 0, usage("--options must be a JSON list with at least two {name, outcome} entries")
	}
	if *desc == "" || *chosen == "" || *reason == "" {
		return nil, 0, usage("--description, --chosen and --reason are required")
	}
	found := false
	for _, o := range options {
		if strings.TrimSpace(o.Outcome) == "" {
			return nil, 0, refuse("missing-outcome", "The option %q has no description of what it means for the user. Describe each option by its result, not by a technical name.", o.Name)
		}
		found = found || o.Name == *chosen
	}
	if !found {
		return nil, 0, usage("--chosen must be one of the option names")
	}
	s, err := state.Update(a.Project, func(s *state.State) error {
		ph := *phase
		if ph == "" {
			ph = s.Phase
		}
		s.Decisions = append(s.Decisions, state.Decision{ID: fmt.Sprintf("D-%02d", len(s.Decisions)+1), Phase: ph, Topic: *topic, Description: *desc, Options: options, Chosen: *chosen, Reason: *reason, At: state.Now()})
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"recorded": s.Decisions[len(s.Decisions)-1].ID}, 0, nil
}

// cmdReference manages the products the user wants to resemble (SwR-034).
func cmdReference(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: reference add|grant|deny|note --name X [--text \"...\"]")
	}
	fs := newFlags("reference")
	name := fs.String("name", "", "product name")
	text := fs.String("text", "", "what was learned (note only)")
	if _, err := parseFlags(fs, args[1:]); err != nil {
		return nil, 0, err
	}
	if *name == "" {
		return nil, 0, usage("--name is required")
	}
	sub := args[0]
	s, err := state.Update(a.Project, func(s *state.State) error {
		var ref *state.Reference
		for i := range s.References {
			if strings.EqualFold(s.References[i].Name, *name) {
				ref = &s.References[i]
			}
		}
		if sub == "add" {
			if ref == nil {
				s.References = append(s.References, state.Reference{Name: *name, Status: state.RefPending, At: state.Now()})
			}
			return nil
		}
		if ref == nil {
			return refuse("unknown-reference", "Run `reference add` first.")
		}
		switch sub {
		case "grant":
			ref.Status = state.RefGranted
		case "deny":
			ref.Status = state.RefDenied // the function stays, without outside information
		case "note":
			if ref.Status != state.RefGranted {
				return refuse("permission-required", "The user has not given permission to look up %s. Ask first, then run `reference grant`.", ref.Name)
			}
			if *text == "" {
				return usage("--text is required")
			}
			ref.Notes = append(ref.Notes, *text)
		default:
			return usage("usage: reference add|grant|deny|note")
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"references": s.References}, 0, nil
}

// buildContext is the single context the building agent receives (SwR-038).
func buildContext(a *App, s *state.State) (map[string]any, error) {
	if !s.AllApproved() {
		return nil, refuse("documents-not-approved", "The four documents must be approved before building. Missing: %s.", strings.Join(notApproved(s), ", "))
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, err
	}
	docs := map[string]any{}
	prio := map[string][]string{}
	for _, p := range state.DocPhases {
		rs := reqViews(set, p)
		docs[p] = rs
		for _, r := range rs {
			prio[r.Priority] = append(prio[r.Priority], r.ID)
		}
	}
	for k := range prio {
		sort.Strings(prio[k])
	}
	return map[string]any{"requirements": docs, "decisions": s.Decisions, "assumptions": assumptionList(s), "priorities": prio, "references": s.References}, nil
}

func notApproved(s *state.State) []string {
	var out []string
	for _, p := range state.DocPhases {
		if s.Phases[p].Status != state.StatusApproved {
			out = append(out, docName(p))
		}
	}
	return out
}

func cmdContext(a *App, args []string) (any, int, error) {
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil {
		return nil, 0, err
	}
	return mapOrErr(buildContext(a, s))
}

func mapOrErr(m map[string]any, err error) (any, int, error) { return m, 0, err }

// cmdBuild starts the construction: the context plus the rules for tests.
func cmdBuild(a *App, args []string) (any, int, error) {
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil {
		return nil, 0, err
	}
	ctx, err := buildContext(a, s)
	if err != nil {
		return nil, 0, err
	}
	ctx["next"] = "Build only what the requirements say. List the tests in requirements/tests.json (each with the SwR it covers), run them, record each result with `board record --test ID --result pass|fail [--plain \"...\"]`, and run `done`. Never call the product finished while a test fails."
	return ctx, 0, nil
}

// cmdBoard: `board`, `board summary`, `board record`.
func cmdBoard(a *App, args []string) (any, int, error) {
	sub := ""
	if len(args) > 0 && (args[0] == "summary" || args[0] == "record") {
		sub, args = args[0], args[1:]
	}
	fs := newFlags("board")
	text := fs.Bool("text", false, "plain text, for answering in the chat")
	test := fs.String("test", "", "test id (record)")
	result := fs.String("result", "", "pass or fail (record)")
	plain := fs.String("plain", "", "what is wrong, in plain words (record, needed for fail)")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	if sub == "record" {
		if *test == "" || *result == "" {
			return nil, 0, usage("usage: board record --test ID --result pass|fail [--plain \"...\"]")
		}
		if err := board.RecordResult(a.Project, *test, *result, *plain); err != nil {
			return nil, 0, asValidation(err)
		}
		set, _, _ := loadSet(a)
		res, _ := board.LoadResults(a.Project)
		bd := board.Build(set, res)
		out := map[string]any{"recorded": *test, "result": *result, "pass": bd.Pass, "fail": bd.Fail, "pending": bd.Pending, "finished": bd.Finished}
		if *result == board.Fail {
			out["next"] = "Tell the user in plain words what is not working, that the product is NOT finished yet, and what you will do next. Offer a diagram if it helps."
		}
		return out, 0, nil
	}
	s, _ := state.Load(a.Project)
	if s != nil && sub == "summary" {
		if err := requireLanguage(s); err != nil {
			return nil, 0, err
		}
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, 0, err
	}
	res, err := board.LoadResults(a.Project)
	if err != nil {
		return nil, 0, err
	}
	b := board.Build(set, res)
	if sub == "summary" {
		return map[string]any{"lines": board.Summary(b), "finished": b.Finished}, 0, nil
	}
	if !*text {
		return b, 0, nil
	}
	var sb strings.Builder
	icon := map[string]string{board.Pass: "🟢", board.Fail: "🔴", board.Pending: "🟡"}
	if b.Finished {
		sb.WriteString("Everything you asked for works.\n\n")
	} else {
		sb.WriteString("The product is NOT finished yet.\n\n")
	}
	for _, r := range b.Rows {
		fmt.Fprintf(&sb, "%s %s (%s)\n", icon[r.Status], r.Text, r.ID)
		for _, t := range r.Tests {
			if t.Status == board.Fail {
				fmt.Fprintf(&sb, "    ↳ %s: %s\n", t.Name, t.Explain)
			}
		}
	}
	return plainText(strings.TrimRight(sb.String(), "\n")), 0, nil
}

// cmdReport is the security and privacy report; `report attest` records the reviewer's verdict.
func cmdReport(a *App, args []string) (any, int, error) {
	if len(args) > 0 && args[0] == "attest" {
		fs := newFlags("report attest")
		id := fs.String("id", "", "risk id")
		status := fs.String("status", "", "covered, pending or issue")
		note := fs.String("note", "", "what you looked at")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		if err := security.Attest(a.Project, *id, *status, *note); err != nil {
			return nil, 0, usage("%v", err)
		}
		return map[string]any{"attested": *id, "status": *status}, 0, nil
	}
	fs := newFlags("report")
	text := fs.Bool("text", false, "plain text, for answering in the chat")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	s, _ := state.Load(a.Project)
	if s != nil {
		if err := requireLanguage(s); err != nil {
			return nil, 0, err
		}
	}
	rep := security.Scan(a.Project, s)
	if !*text {
		return rep, 0, nil
	}
	icon := map[string]string{security.Covered: "🟢 covered", security.Pending: "🟡 pending", security.Issue: "🔴 needs attention", security.NotApplicable: "⚪ not applicable"}
	var sb strings.Builder
	fmt.Fprintf(&sb, "%d covered · %d to fix · %d pending\n\n", rep.Covered, rep.Issues, rep.Pending)
	for _, it := range rep.Items {
		fmt.Fprintf(&sb, "%s — %s\n    %s\n", icon[it.Status], it.Title, it.Plain)
		for _, e := range it.Evidence {
			fmt.Fprintf(&sb, "    where: %s:%d\n", e.File, e.Line)
		}
	}
	return plainText(strings.TrimRight(sb.String(), "\n")), 0, nil
}

// cmdResults handles `results accept`: the user said they want to see the results (SwR-044).
func cmdResults(a *App, args []string) (any, int, error) {
	if len(args) == 0 || args[0] != "accept" {
		return nil, 0, usage("usage: results accept --quote \"the user's answer\"")
	}
	fs := newFlags("results accept")
	quote := fs.String("quote", "", "the user's own words")
	if _, err := parseFlags(fs, args[1:]); err != nil {
		return nil, 0, err
	}
	if len(*quote) < 2 {
		return nil, 0, usage("--quote with the user's own words is required")
	}
	_, err := state.Update(a.Project, func(s *state.State) error {
		if !s.Finished {
			return refuse("not-finished", "The product is not finished yet.")
		}
		s.ResultsAccepted = state.Now()
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"accepted": true}, 0, nil
}

func cmdShow(a *App, args []string) (any, int, error) {
	fs := newFlags("show")
	noOpen := fs.Bool("no-open", false, "print the link instead of opening the browser")
	timeout := fs.Duration("timeout", 3600e9, "overall limit")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	if len(pos) != 1 || (pos[0] != "board" && pos[0] != "report") {
		return nil, 0, usage("usage: show board|report")
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil {
		return nil, 0, err
	}
	if s.Finished && s.ResultsAccepted == "" {
		return nil, 0, needAuth("results-not-accepted", "Ask the user whether they want to see the results, then record their answer with `results accept`.")
	}
	if s.Mode == state.ModeChat {
		return map[string]any{"status": "chat", "message": "The user chose the chat. Use `board --text` or `report --text` instead."}, 0, nil
	}
	labels := map[string]string{"startTab": map[string]string{"board": "board", "report": "security"}[pos[0]]}
	out, err := ui.Run(contextBackground(), ui.Options{Project: a.Project, Mode: "show", Phase: s.Phase, Title: pos[0], Labels: labels, NoOpen: *noOpen, Timeout: *timeout, Notice: a.Err})
	if err != nil {
		return nil, 0, err
	}
	res := map[string]any{"status": out.Status, "browserOpened": out.Opened, "message": out.Message}
	if out.Status == ui.NotLoaded {
		res["options"] = []string{"ui", "chat"}
	}
	return res, 0, nil
}

// cmdDone closes the construction, only when every requirement has a passing test (SwR-042).
func cmdDone(a *App, args []string) (any, int, error) {
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if !s.AllApproved() {
		return nil, 0, refuse("documents-not-approved", "The four documents are not all approved yet: %s.", strings.Join(notApproved(s), ", "))
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, 0, err
	}
	res, err := board.LoadResults(a.Project)
	if err != nil {
		return nil, 0, err
	}
	b := board.Build(set, res)
	if !b.Finished { // StR-11: not finished while a test fails or is missing
		return nil, 0, refuse("product-not-finished", "The product is not finished: a test fails or a requirement has no passing test. Explain it in plain words and keep working.").
			with("unmet", b.Problems).with("fail", b.Fail).with("pending", b.Pending)
	}
	if err := checkLint(a.Project, s); err != nil {
		return nil, 0, err
	}
	if _, err := state.Update(a.Project, func(s *state.State) error { s.Phase, s.Finished = "done", true; return nil }); err != nil {
		return nil, 0, err
	}
	return map[string]any{"finished": true, "next": "Ask the user whether they want to see the results. If yes, record their answer with `results accept`, then run `show board` (or `board --text` in chat mode) and the security report (`show report`)."}, 0, nil
}

func cmdDoctor(a *App, args []string) (any, int, error) {
	fs := newFlags("doctor")
	install := fs.Bool("install", false, "install what is missing (needs --approved)")
	approved := fs.Bool("approved", false, "the user explicitly authorized the installation in this session")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	r := doctor.Run(a.Project)
	if *install {
		if !*approved {
			return nil, 0, needAuth("install-not-authorized", "Nothing was installed. Explain in plain words what would be installed and why, ask the user, and run again with --approved only after their explicit yes.").
				with("wouldInstall", r.MissingTools())
		}
		return map[string]any{"installed": false, "message": "Installing tools is done by the agent with the user's system, following the instructions in `plan`.", "plan": r.MissingTools()}, 0, nil
	}
	if !r.OK {
		return r, ExitCondition, nil
	}
	return r, 0, nil
}

// diagramText builds the description of the diagram types that come from the project (SwR-047).
func (a *App) diagramText(kind string) (string, error) {
	switch kind {
	case "phases":
		s, err := state.Load(a.Project)
		if err != nil {
			return "", err
		}
		var b strings.Builder
		b.WriteString("title: Phases\ndirection: LR\n")
		for _, p := range state.DocPhases {
			fmt.Fprintf(&b, "%s: %s | %s\n", p, docName(p), s.Phases[p].Status)
		}
		b.WriteString("exp: Export | DOCX, ODT or Markdown\nbrs -> strs: approved\nstrs -> syrs: approved\nsyrs -> srs: approved\nsrs -> exp: approved\n")
		return b.String(), nil
	case "trace":
		set, _, err := loadSet(a)
		if err != nil {
			return "", err
		}
		var b strings.Builder
		b.WriteString("title: Traceability\ndirection: LR\n")
		prev := ""
		for _, l := range reqdoc.Levels {
			n := 0
			if d := set.Docs[l.Phase]; d != nil {
				n = len(d.Reqs)
			}
			fmt.Fprintf(&b, "%s: %s | %d requirements\n", l.Prefix, docName(l.Phase), n)
			if prev != "" {
				fmt.Fprintf(&b, "%s -> %s: traces to\n", l.Prefix, prev)
			}
			prev = l.Prefix
		}
		return b.String(), nil
	case "tests":
		set, _, err := loadSet(a)
		if err != nil {
			return "", err
		}
		res, err := board.LoadResults(a.Project)
		if err != nil {
			return "", err
		}
		bd := board.Build(set, res)
		var b strings.Builder
		b.WriteString("title: Test status\ndirection: LR\nneeds: What you asked for | " + fmt.Sprintf("%d things", len(bd.Rows)) + "\n")
		fmt.Fprintf(&b, "ok: Works | %d\nbad: Does not work | %d\nwait: Not checked yet | %d\n", bd.Pass, bd.Fail, bd.Pending)
		b.WriteString("needs -> ok: passing\nneeds -> bad: failing\nneeds -> wait: no result\n")
		return b.String(), nil
	}
	return "", usage("--type must be phases, trace, architecture or tests")
}

// lintConfigs are the files that show a linter is set up (SwR-078).
var lintConfigs = []string{".golangci.yml", ".golangci.yaml", "biome.json", "biome.jsonc", ".eslintrc", ".eslintrc.json", ".eslintrc.js", "eslint.config.js", "eslint.config.mjs", "ruff.toml", ".ruff.toml", ".flake8", ".pylintrc", ".rubocop.yml", ".shellcheckrc", "clippy.toml", ".clippy.toml", "checkstyle.xml", ".stylelintrc", ".stylelintrc.json"}

// checkLint refuses to finish a build when linting was neither set up nor
// explicitly declined as a recorded decision.
func checkLint(project string, s *state.State) error {
	for _, d := range s.Decisions {
		if d.Topic != "lint" {
			continue
		}
		if strings.EqualFold(d.Chosen, "none") || strings.EqualFold(d.Chosen, "declined") {
			return nil // the user chose no linter and the decision is on record
		}
		break
	}
	for _, f := range lintConfigs {
		if _, err := os.Stat(filepath.Join(project, f)); err == nil {
			return nil
		}
	}
	return refuse("lint-not-configured", "The project has no linter configuration. Set up a linter that meets the lint requirements (fast, pinned version, plain-language messages) and run it, or record the user's refusal with `decision add --topic lint --chosen none`. Never skip it silently.")
}

// cmdReadme writes the default README.md of the user's project (SwR-080).
func cmdReadme(a *App, args []string) (any, int, error) {
	fs := newFlags("readme")
	run := fs.String("run", "", "how to run the product, only what was verified")
	lic := fs.String("license", "", "licence the user chose")
	force := fs.Bool("overwrite", false, "replace an existing README.md (only after the user said yes)")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil {
		return nil, 0, err
	}
	if !s.AllApproved() {
		return nil, 0, refuse("documents-not-approved", "The four documents must be approved before the README is written. Missing: %s.", strings.Join(notApproved(s), ", "))
	}
	target := filepath.Join(a.Project, "README.md")
	if _, err := os.Stat(target); err == nil && !*force {
		return nil, 0, refuse("readme-exists", "README.md already exists. Ask the user whether to replace it; run again with --overwrite only after their yes.")
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, 0, err
	}
	in := readme.Input{Name: s.Project, Language: s.Language, Run: *run, License: *lic}
	first := func(phase string, n int) []string {
		var out []string
		if d := set.Docs[phase]; d != nil {
			for _, r := range d.Reqs {
				if len(out) < n {
					out = append(out, r.Text)
				}
			}
		}
		return out
	}
	if p := first("brs", 1); len(p) == 1 {
		in.Purpose = p[0]
	}
	in.Needs = first("strs", 3)
	res, _ := board.LoadResults(a.Project)
	if res != nil {
		for _, t := range res.Tests {
			if t.Status == board.Pass {
				in.Works = append(in.Works, t.Name)
			}
		}
	}
	for _, f := range []string{"requirements/BRS.md", "requirements/StRS.md", "requirements/SyRS.md", "requirements/SRS.md"} {
		if _, err := os.Stat(filepath.Join(a.Project, f)); err == nil {
			in.Files = append(in.Files, f)
		}
	}
	if err := os.WriteFile(target, []byte(readme.Build(in)), 0o644); err != nil {
		return nil, 0, err
	}
	out := map[string]any{"written": "README.md"}
	if s.Language != "en" && s.Language != "es" {
		out["next"] = "The fixed headings are in English; translate them into the user's language."
	}
	if *run == "" || *lic == "" {
		out["pending"] = "The README has a placeholder for the way to run it or the licence. Ask the user, then write it again with --run / --license --overwrite."
	}
	return out, 0, nil
}
