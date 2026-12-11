package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"assistantengineer/internal/sizing"
	"assistantengineer/internal/state"
)

func cmdInit(a *App, args []string) (any, int, error) {
	fs := newFlags("init")
	name := fs.String("project", "", "project name (written in this folder)")
	folderName := fs.String("name", "", "project name: the project is created in its own snake_case folder inside this one")
	lang := fs.String("language", "", "language the user chose")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	if *folderName != "" {
		return initInFolder(a, *folderName, *lang)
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

// initInFolder creates the project in <current folder>/<snake_case name>. A folder
// that already holds another project gets a numeric suffix; the same project is reused (SwR-084).
func initInFolder(a *App, name, lang string) (any, int, error) {
	base := state.FolderName(name)
	folder := base
	for n := 2; ; n++ {
		dir := filepath.Join(a.Project, folder)
		s, err := state.Load(dir)
		if err != nil { // no project there: free to use
			break
		}
		if s.Project == name {
			break
		}
		folder = fmt.Sprintf("%s_%d", base, n)
	}
	dir := filepath.Join(a.Project, folder)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, 0, err
	}
	if _, err := state.Load(dir); err != nil {
		if _, err := state.Init(dir); err != nil {
			return nil, 0, err
		}
	}
	s, err := state.Update(dir, func(s *state.State) error {
		s.Project = name
		if lang != "" {
			s.Language = lang
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"projectDir": dir, "folder": folder, "phase": s.Phase,
		"next": "From now on pass `--dir " + dir + "` to every command. Tell the user in one sentence that the project lives in the folder " + folder + "."}, 0, nil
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
		res := map[string]any{"initialised": false, "nextActions": []string{"Ask the user which language to use, then run `init --language <code> --name \"<project name>\"`. If `projects` lists earlier projects, offer to resume one (use `--dir <dir>`) or start a new one."}}
		if found := state.FindProjects(a.Project); len(found) > 0 {
			res["projects"] = found
		}
		return res, 0, nil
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
	var assumptions []map[string]any
	for _, x := range s.Answers {
		if x.Source == state.SourceAssumption || x.Source == state.SourceDelegated {
			assumptions = append(assumptions, map[string]any{"id": x.ID, "phase": x.Phase, "question": x.Question, "value": x.Value, "source": x.Source})
		}
	}
	var warnings []map[string]string
	if s.Restored {
		warnings = append(warnings, map[string]string{"code": "state-restored", "message": "The progress file was damaged and was restored from its backup. Tell the user in plain words that their confirmed answers are safe."})
	}
	if s.PersonalData {
		warnings = append(warnings, map[string]string{"code": "personal-data", "message": personalDataWarning})
	}
	var pending []string
	if s.Finished && s.ResultsAccepted == "" {
		pending = append(pending, "offer-results")
	}
	view := map[string]any{
		"initialised": true, "project": s.Project, "language": s.Language, "mode": s.Mode, "idea": s.Idea,
		"size": nilIfEmpty(s.Size), "sizeProposed": nilIfEmpty(s.SizeProposed), "sizeConfirmed": s.SizeConfirmed, "phase": s.Phase, "phases": phases,
		"assumptions": assumptions, "warnings": warnings, "pendingActions": pending, "personalData": s.PersonalData,
		"currentQuestion":  currentQuestion(s),
		"questions":        map[string]any{"asked": s.Asked(s.Phase), "budget": state.Budget(s.Size), "remaining": s.Remaining(s.Phase), "unanswered": un},
		"answered":         s.Asked(s.Phase),
		"remaining":        s.Remaining(s.Phase),
		"delegatedPending": s.UnresolvedDelegations(),
		"nextActions":      NextActions(a.Project, s),
	}
	if *human {
		return plainText(statusText(s, un)), 0, nil
	}
	return view, 0, nil
}

func nilIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// currentQuestion is the first queued question without an answer (SwR-026).
func currentQuestion(s *state.State) any {
	if q := s.NextQuestion(); q != nil {
		return q
	}
	return nil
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
		add("Ask the next queued questions in the chat as a form and record each reply with `answer set`.")
	}
	if s.Phase == "brs" && s.SizeProposed == "" {
		add("Ask the sizing questions, then run `classify --months N --signals ...` and show the user the result and the reasons.")
	}
	if s.SizeProposed != "" && !s.SizeConfirmed {
		add("Explain the size classification and ask the user to confirm or correct it, then run `confirm size`.")
	}
	switch s.Phase {
	case "brs", "strs", "syrs", "srs":
		ps := s.Phases[s.Phase]
		switch ps.Status {
		case state.StatusOpen:
			add("Write or revise requirements/%s.md, run `check %s`, attest the judgement items, then `request %s`.", docName(s.Phase), s.Phase, s.Phase)
		case state.StatusAwaitingApproval:
			add("Ask the user to review requirements/%s.md and approve it; only their explicit yes allows `approve %s --quote \"...\"`.", docName(s.Phase), s.Phase)
		}
	case "build":
		add("All four documents are approved. Follow the build-and-verify skill: build, test, `board record`, then offer to show the board.")
	case "done":
		add("The product is finished. Ask whether they want to see the results (`results accept`), then `board --text` and `report --text`.")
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

// signalNames are the five signals of the size rules, as `classify --signals` takes them.
var signalNames = []string{"users-over-1000", "complex-architecture", "sensitive-data", "legal-processes", "manual-labor"}

// cmdClassify computes the size and keeps it as a proposal: the size itself stays
// empty until the user confirms it (SwR-014, SwR-015).
func cmdClassify(a *App, args []string) (any, int, error) {
	fs := newFlags("classify")
	months := fs.Float64("months", -1, "approximate duration in months")
	signals := fs.String("signals", "", "comma separated: "+strings.Join(signalNames, ", "))
	reasons := fs.String("architecture-reasons", "", "comma separated reasons the architecture is complex")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	if *months < 0 {
		return nil, 0, usage("--months is required")
	}
	var sig state.Signals
	for _, n := range strings.Split(*signals, ",") {
		switch strings.TrimSpace(n) {
		case "":
		case "users-over-1000":
			sig.UsersOver1000 = true
		case "complex-architecture":
			sig.ComplexArchitecture = true
		case "sensitive-data":
			sig.SensitiveData = true
		case "legal-processes":
			sig.LegalProcesses = true
		case "manual-labor":
			sig.ManualLabor = true
		default:
			return nil, 0, usage("unknown signal %q; use %s", n, strings.Join(signalNames, ", "))
		}
	}
	if *reasons != "" {
		sig.ArchitectureReasons = strings.Split(*reasons, ",")
	}
	res := sizing.Classify(*months, sig)
	_, err := state.Update(a.Project, func(s *state.State) error {
		s.DurationMonths, s.Signals, s.SizeProposed, s.SizeReasons = *months, sig, res.Size, res.Reasons
		s.Size, s.SizeConfirmed = "", false
		if sig.SensitiveData {
			s.PersonalData = true
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	out := map[string]any{"size": res.Size, "confirmed": false, "signals": res.Signals, "reasons": res.Reasons, "questionsPerPhase": res.Budget,
		"next": "Tell the user the size and why, in plain words, and ask them to confirm or correct it. Then run `confirm size`."}
	if sig.SensitiveData {
		out["warning"] = personalDataWarning
	}
	return out, 0, nil
}

const personalDataWarning = "Personal data is involved: warn the user and suggest importing the data-protection document that applies in their country. Do not add law text yourself."

// cmdConfirm handles `confirm size [--override small|medium|large]`.
func cmdConfirm(a *App, args []string) (any, int, error) {
	if len(args) == 0 || args[0] != "size" {
		return nil, 0, usage("usage: confirm size [--override small|medium|large]")
	}
	fs := newFlags("confirm size")
	override := fs.String("override", "", "size the user chose instead (small, medium or large)")
	if _, err := parseFlags(fs, args[1:]); err != nil {
		return nil, 0, err
	}
	s, err := state.Update(a.Project, func(s *state.State) error {
		if s.SizeProposed == "" {
			return refuse("size-not-classified", "Run `classify` first.")
		}
		s.Size = s.SizeProposed
		if *override != "" {
			if *override != "small" && *override != "medium" && *override != "large" {
				return usage("the override must be small, medium or large")
			}
			if *override != s.Size {
				s.SizeReasons = append(s.SizeReasons, "the user corrected the size to "+*override)
			}
			s.Size = *override
		}
		s.SizeConfirmed = true
		s.SizeConfirmedAt = state.Now()
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"size": s.Size, "confirmed": true, "questionsPerPhase": state.Budget(s.Size)}, 0, nil
}

// cmdOpen tries to open a phase; a locked phase stays locked (SwR-009).
func cmdOpen(a *App, args []string) (any, int, error) {
	if len(args) != 1 {
		return nil, 0, usage("usage: open <brs|strs|syrs|srs>")
	}
	var opened string
	_, err := state.Update(a.Project, func(s *state.State) error {
		if err := s.OpenPhase(args[0]); err != nil {
			return refuse("phase-locked", "%v", err)
		}
		opened = args[0]
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"opened": opened}, 0, nil
}

// mustJSON is used by tests and a few commands.
func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
