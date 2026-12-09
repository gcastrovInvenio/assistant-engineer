package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"assistantengineer/internal/sizing"
	"assistantengineer/internal/state"
)

func cmdInit(a *App, args []string) (any, int, error) {
	fs := newFlags("init")
	name := fs.String("project", "", "project name")
	lang := fs.String("language", "", "language the user chose")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	s, err := state.Init(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if *name != "" || *lang != "" {
		s, err = state.Update(a.Project, func(s *state.State) error {
			s.Project, s.Language = *name, *lang
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
	}
	return map[string]any{"created": state.Path(a.Project), "phase": s.Phase}, 0, nil
}

type phaseView struct {
	Status     string `json:"status"`
	GatePassed bool   `json:"gatePassed"`
	Approved   string `json:"approvedAt,omitempty"`
}

func cmdStatus(a *App, args []string) (any, int, error) {
	fs := newFlags("status")
	human := fs.Bool("text", false, "plain text for the user")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return map[string]any{"initialised": false, "nextActions": []string{"Run `init`, then ask the user which language to use (always the first question of a session)."}}, 0, nil
	}
	phases := map[string]phaseView{}
	for _, p := range state.DocPhases {
		ps := s.Phases[p]
		phases[p] = phaseView{ps.Status, ps.GatePassed, ps.ApprovedAt}
	}
	var un []string
	for _, q := range s.Unanswered() {
		un = append(un, q.ID)
	}
	view := map[string]any{
		"initialised": true, "project": s.Project, "language": s.Language, "mode": s.Mode, "idea": s.Idea,
		"size": s.Size, "sizeConfirmed": s.SizeConfirmed, "phase": s.Phase, "phases": phases,
		"questions":        map[string]any{"asked": s.Asked(s.Phase), "budget": state.Budget(s.Size), "remaining": s.Remaining(s.Phase), "unanswered": un},
		"delegatedPending": s.UnresolvedDelegations(),
		"nextActions":      NextActions(a.Project, s),
	}
	if *human {
		return plainText(statusText(s, un)), 0, nil
	}
	return view, 0, nil
}

func statusText(s *state.State, un []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Project: %s\nPhase: %s", orDash(s.Project), s.Phase)
	if s.Size != "" {
		fmt.Fprintf(&b, " · size: %s", s.Size)
	}
	fmt.Fprintf(&b, "\nQuestions this phase: %d of %d asked, %d waiting", s.Asked(s.Phase), state.Budget(s.Size), len(un))
	return b.String()
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// NextActions says in words what the agent should do now. It is advice only;
// the gates enforce the rules.
func NextActions(project string, s *state.State) []string {
	var out []string
	add := func(f string, a ...any) { out = append(out, fmt.Sprintf(f, a...)) }
	if s.Language == "" {
		add("Ask which language to use (first question of the session) and run `set language <code>`.")
		return out
	}
	if s.Project == "" || s.Idea == "" {
		add("Ask for the project name and a one-sentence idea; run `set project` and `set idea`.")
	}
	if ids := s.UnresolvedDelegations(); len(ids) > 0 {
		add("Choose a value for the delegated question(s) %v and record it with `answer set --assumption`; the user must see it as an assumption.", ids)
	}
	if un := s.Unanswered(); len(un) > 0 {
		if s.Mode == state.ModeChat {
			add("Ask the next queued question in the chat (`next`) and record the reply with `answer set`.")
		} else {
			add("Resume the interface with `ask --resume` (run it in the background so the chat stays free).")
		}
	}
	if s.Phase == "brs" && s.Size == "" {
		add("Ask the sizing questions, then run `size classify` and show the user the result and the reasons.")
	}
	if s.Size != "" && !s.SizeConfirmed {
		add("Explain the size classification and ask the user to confirm or correct it, then run `size confirm`.")
	}
	switch s.Phase {
	case "brs", "strs", "syrs", "srs":
		ps := s.Phases[s.Phase]
		switch ps.Status {
		case state.StatusOpen:
			add("Write or revise requirements/%s.md, run `gate check %s`, attest the judgement items, then `gate request %s`.", docName(s.Phase), s.Phase, s.Phase)
		case state.StatusAwaitingApproval:
			add("Ask the user to review requirements/%s.md and approve it; only their explicit yes allows `gate approve %s --quote \"...\"`.", docName(s.Phase), s.Phase)
		}
	case "build":
		add("All four documents are approved. Follow the build-and-verify skill: build, test, `results record`, then offer to show the board.")
	case "done":
		add("The product is finished. Offer the board and the security report (`show board`, `show security`).")
	}
	return out
}

func docName(phase string) string {
	return map[string]string{"brs": "BRS", "strs": "StRS", "syrs": "SyRS", "srs": "SRS"}[phase]
}

func cmdSet(a *App, args []string) (any, int, error) {
	if len(args) < 2 {
		return nil, 0, usage("usage: set language|project|idea|mode|pending-marker <value>")
	}
	key, val := args[0], strings.TrimSpace(strings.Join(args[1:], " "))
	if val == "" {
		return nil, 0, usage("the value is empty")
	}
	_, err := state.Update(a.Project, func(s *state.State) error {
		switch key {
		case "language":
			s.Language = val
		case "project":
			s.Project = val
		case "idea":
			s.Idea = val
		case "mode":
			if val != state.ModeUI && val != state.ModeChat {
				return errors.New("mode must be ui or chat")
			}
			s.Mode = val
		case "pending-marker": // extra expression in the user's language that means "to be decided"
			s.ExtraPending = append(s.ExtraPending, val)
		default:
			return fmt.Errorf("unknown setting %q", key)
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"ok": true, key: val}, 0, nil
}

func cmdSize(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: size classify|confirm [options]")
	}
	switch args[0] {
	case "classify":
		fs := newFlags("size classify")
		months := fs.Float64("months", -1, "approximate duration in months")
		users := fs.Bool("users-over-1000", false, "more than 1000 users")
		complexArch := fs.Bool("complex-architecture", false, "dedicated server, real-time data, special external permissions or cloud services")
		reasons := fs.String("architecture-reasons", "", "comma separated reasons")
		sensitive := fs.Bool("sensitive-data", false, "personal or sensitive data")
		legal := fs.Bool("legal-processes", false, "legal processes")
		manual := fs.Bool("manual-labor", false, "manual labour")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		if *months < 0 {
			return nil, 0, usage("--months is required")
		}
		sig := state.Signals{UsersOver1000: *users, ComplexArchitecture: *complexArch, SensitiveData: *sensitive, LegalProcesses: *legal, ManualLabor: *manual}
		if *reasons != "" {
			sig.ArchitectureReasons = strings.Split(*reasons, ",")
		}
		res := sizing.Classify(*months, sig)
		_, err := state.Update(a.Project, func(s *state.State) error {
			s.DurationMonths, s.Signals, s.Size, s.SizeReasons, s.SizeConfirmed = *months, sig, res.Size, res.Reasons, false
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		out := map[string]any{"size": res.Size, "signals": res.Signals, "reasons": res.Reasons, "questionsPerPhase": res.Budget, "confirmed": false,
			"next": "Tell the user the size and why, in plain words, and ask them to confirm or correct it. Then run `size confirm`."}
		if sig.SensitiveData {
			out["warning"] = "Personal data is involved: warn the user and suggest importing the data-protection document that applies in their country. Do not add law text yourself."
		}
		return out, 0, nil
	case "confirm":
		fs := newFlags("size confirm")
		override := fs.String("size", "", "size the user chose instead (small, medium or large)")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		s, err := state.Update(a.Project, func(s *state.State) error {
			if s.Size == "" {
				return errors.New("classify first")
			}
			if *override != "" {
				if *override != "small" && *override != "medium" && *override != "large" {
					return errors.New("size must be small, medium or large")
				}
				if *override != s.Size {
					s.SizeReasons = append(s.SizeReasons, "the user corrected the size to "+*override)
				}
				s.Size = *override
			}
			s.SizeConfirmed = true
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"size": s.Size, "confirmed": true, "questionsPerPhase": state.Budget(s.Size)}, 0, nil
	}
	return nil, 0, usage("usage: size classify|confirm")
}

// mustJSON is used by tests and a few commands.
func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
