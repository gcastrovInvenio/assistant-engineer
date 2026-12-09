package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"assistantengineer"
	"assistantengineer/internal/audit"
	"assistantengineer/internal/board"
	"assistantengineer/internal/diagram"
	"assistantengineer/internal/doctor"
	"assistantengineer/internal/export"
	"assistantengineer/internal/gate"
	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/security"
	"assistantengineer/internal/state"
	"assistantengineer/internal/ui"
)

func phaseArg(s string) (string, error) {
	s = strings.ToLower(s)
	for _, p := range state.DocPhases {
		if p == s {
			return p, nil
		}
	}
	return "", usage("phase must be one of brs, strs, syrs, srs")
}

func cmdGate(a *App, args []string) (any, int, error) {
	if len(args) < 2 {
		return nil, 0, usage("usage: gate list|check|attest|request|approve <phase> ...")
	}
	sub := args[0]
	phase, err := phaseArg(args[1])
	if err != nil {
		return nil, 0, err
	}
	rest := args[2:]
	switch sub {
	case "list":
		cl, err := gate.LoadChecklist(phase)
		return cl, 0, err
	case "check":
		s, err := state.Load(a.Project)
		if err != nil {
			return nil, 0, err
		}
		rep, err := gate.Check(a.Project, s, phase)
		if err != nil {
			return nil, 0, err
		}
		return rep, 0, nil
	case "attest":
		fs := newFlags("gate attest")
		note := fs.String("note", "", "what you checked")
		pos, err := parseFlags(fs, rest)
		if err != nil {
			return nil, 0, err
		}
		if len(pos) != 2 {
			return nil, 0, usage("usage: gate attest <phase> <item> pass|fail --note \"...\"")
		}
		_, err = state.Update(a.Project, func(s *state.State) error { return gate.Attest(s, phase, pos[0], pos[1], *note) })
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"attested": pos[0], "result": pos[1]}, 0, nil
	case "request":
		var rep *gate.Report
		var gerr error
		_, err := state.Update(a.Project, func(s *state.State) error {
			rep, gerr = gate.RequestApproval(a.Project, s, phase)
			// a failed gate is still recorded so the state shows it
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		if gerr != nil {
			return rep, 0, gerr
		}
		return map[string]any{"status": "awaiting_approval", "next": "Ask the user to open requirements/" + docName(phase) + ".md (or the exported file), read it and say whether they approve it or want changes. Do not approve on their behalf.", "report": rep}, 0, nil
	case "approve":
		fs := newFlags("gate approve")
		quote := fs.String("quote", "", "the user's own words approving the phase")
		if _, err := parseFlags(fs, rest); err != nil {
			return nil, 0, err
		}
		var opened string
		s, err := state.Update(a.Project, func(s *state.State) error {
			if err := gate.Approve(a.Project, s, phase, *quote); err != nil {
				return err
			}
			opened = s.Phase
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"approved": phase, "currentPhase": s.Phase, "opened": opened}, 0, nil
	}
	return nil, 0, usage("unknown gate command %q", sub)
}

func loadSet(a *App) (*reqdoc.Set, *state.State, error) {
	s, _ := state.Load(a.Project)
	var extra []string
	if s != nil {
		extra = s.ExtraPending
	}
	set, err := reqdoc.Load(a.Project, extra)
	return set, s, err
}

func cmdLint(a *App, args []string) (any, int, error) {
	fs := newFlags("lint")
	strict := fs.Bool("strict", false, "exit 1 when there are errors")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, 0, err
	}
	phases := state.DocPhases
	if len(pos) > 0 && pos[0] != "all" {
		p, err := phaseArg(pos[0])
		if err != nil {
			return nil, 0, err
		}
		phases = []string{p}
	}
	res := map[string]any{}
	total := 0
	for _, p := range phases {
		if set.Docs[p] == nil && len(pos) == 0 {
			continue
		}
		is := reqdoc.Lint(set, p, reqdoc.OptionsFor(p))
		total += reqdoc.Errors(is)
		res[p] = map[string]any{"issues": is, "errors": reqdoc.Errors(is), "requirements": len(set.Docs[p].Safe())}
	}
	code := 0
	if *strict && total > 0 {
		code = ExitFail
	}
	return map[string]any{"errors": total, "documents": res}, code, nil
}

func cmdTrace(a *App, args []string) (any, int, error) {
	fs := newFlags("trace")
	md := fs.Bool("md", false, "print the matrix as a Markdown table")
	check := fs.Bool("check", false, "exit 1 when a requirement is not covered or points nowhere")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	set, _, err := loadSet(a)
	if err != nil {
		return nil, 0, err
	}
	rows := reqdoc.Matrix(set)
	cov := reqdoc.Coverage(set)
	bad := 0
	for _, p := range state.DocPhases {
		if set.Docs[p] != nil {
			for _, i := range reqdoc.Lint(set, p, reqdoc.OptionsFor(p)) {
				if i.Code == "unknown-trace-target" || i.Code == "trace-skips-level" || i.Code == "missing-trace" {
					cov = append(cov, i)
					bad++
				}
			}
		}
	}
	code := 0
	if *check && len(cov) > 0 {
		code = ExitFail
	}
	if *md {
		return plainText(reqdoc.MatrixMarkdown(rows)), code, nil
	}
	return map[string]any{"matrix": rows, "problems": cov}, code, nil
}

func cmdDiagram(a *App, args []string) (any, int, error) {
	fs := newFlags("diagram")
	file := fs.String("file", "-", "diagram text file, or - for standard input")
	out := fs.String("out", "", "output path without extension (writes .svg and .png)")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	if *out == "" {
		return nil, 0, usage("--out is required, for example requirements/diagrams/flow")
	}
	b, err := a.readFileOrStdin(*file)
	if err != nil {
		return nil, 0, err
	}
	r, err := diagram.Render(string(b))
	if err != nil {
		return nil, 0, usage("%v", err)
	}
	base := *out
	if !filepath.IsAbs(base) {
		base = filepath.Join(a.Project, base)
	}
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		return nil, 0, err
	}
	if err := os.WriteFile(base+".svg", r.SVG, 0o644); err != nil {
		return nil, 0, err
	}
	if err := os.WriteFile(base+".png", r.PNG, 0o644); err != nil {
		return nil, 0, err
	}
	res := map[string]any{"svg": base + ".svg", "png": base + ".png", "width": r.Width, "height": r.Height,
		"markdown": fmt.Sprintf("![diagram](%s.png)", filepath.Base(base))}
	if r.Unsupported != "" {
		res["warning"] = "The PNG shows '?' for characters its built-in font cannot draw: " + r.Unsupported + ". The SVG keeps them."
	}
	return res, 0, nil
}

func cmdExport(a *App, args []string) (any, int, error) {
	fs := newFlags("export")
	format := fs.String("format", "docx", "docx, odt or md")
	outDir := fs.String("out", "requirements/export", "output folder")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	if len(pos) != 1 {
		return nil, 0, usage("usage: export <phase|all> --format docx|odt|md")
	}
	var phases []string
	if pos[0] == "all" {
		for _, p := range state.DocPhases {
			if _, err := os.Stat(filepath.Join(a.Project, reqdoc.FileFor(p))); err == nil {
				phases = append(phases, p)
			}
		}
		if len(phases) == 0 {
			return nil, 0, errors.New("there are no requirement documents to export yet")
		}
	} else {
		p, err := phaseArg(pos[0])
		if err != nil {
			return nil, 0, err
		}
		phases = []string{p}
	}
	dst := *outDir
	if !filepath.IsAbs(dst) {
		dst = filepath.Join(a.Project, dst)
	}
	var results []*export.Result
	fallback := false
	for _, p := range phases {
		src := filepath.Join(a.Project, reqdoc.FileFor(p))
		r, err := export.Convert(src, dst, *format)
		if err != nil {
			return nil, 0, fmt.Errorf("%s: %w", p, err)
		}
		fallback = fallback || r.Fallback
		results = append(results, r)
	}
	res := map[string]any{"files": results}
	if fallback {
		res["notice"] = "At least one document could not be written in the requested format, so Markdown was written instead. Tell the user in plain words; nothing they answered was lost."
	}
	return res, 0, nil
}

func cmdResults(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: results record --file tests.json | results show")
	}
	switch args[0] {
	case "record":
		fs := newFlags("results record")
		file := fs.String("file", "-", "JSON file with {\"tests\":[...]}")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		b, err := a.readFileOrStdin(*file)
		if err != nil {
			return nil, 0, err
		}
		var in board.Results
		if err := json.Unmarshal(b, &in); err != nil {
			return nil, 0, usage("results file is not valid JSON: %v", err)
		}
		set, _, err := loadSet(a)
		if err != nil {
			return nil, 0, err
		}
		if _, err := board.Record(a.Project, set, in.Tests); err != nil {
			return nil, 0, err
		}
		bd := board.Build(set, &board.Results{Tests: in.Tests})
		return map[string]any{"recorded": len(in.Tests), "pass": bd.Pass, "fail": bd.Fail, "pending": bd.Pending, "finished": bd.Finished}, 0, nil
	case "show":
		r, err := board.LoadResults(a.Project)
		return r, 0, err
	}
	return nil, 0, usage("usage: results record|show")
}

func cmdBoard(a *App, args []string) (any, int, error) {
	fs := newFlags("board")
	text := fs.Bool("text", false, "plain text, for answering in the chat")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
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

func cmdSecurity(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: security scan [--text] | security attest --id X --status covered|pending|issue --note \"...\"")
	}
	switch args[0] {
	case "scan":
		fs := newFlags("security scan")
		text := fs.Bool("text", false, "plain text, for answering in the chat")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		s, _ := state.Load(a.Project)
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
	case "attest":
		fs := newFlags("security attest")
		id := fs.String("id", "", "risk id")
		status := fs.String("status", "", "covered, pending or issue")
		note := fs.String("note", "", "what you looked at")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		if err := security.Attest(a.Project, *id, *status, *note); err != nil {
			return nil, 0, err
		}
		return map[string]any{"attested": *id, "status": *status}, 0, nil
	}
	return nil, 0, usage("usage: security scan|attest")
}

func cmdI18n(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: i18n set --file labels.json | i18n get")
	}
	p := filepath.Join(a.Project, state.Dir, "i18n.json")
	switch args[0] {
	case "get":
		b, err := os.ReadFile(p)
		if err != nil {
			return map[string]any{}, 0, nil
		}
		var v any
		_ = json.Unmarshal(b, &v)
		return v, 0, nil
	case "set":
		fs := newFlags("i18n set")
		file := fs.String("file", "-", "JSON with {\"labels\":{...},\"security\":{...}}")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		b, err := a.readFileOrStdin(*file)
		if err != nil {
			return nil, 0, err
		}
		var v struct {
			Labels   map[string]string         `json:"labels"`
			Security map[string]map[string]any `json:"security"`
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, 0, usage("not valid JSON: %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, 0, err
		}
		out, _ := json.MarshalIndent(v, "", "  ")
		if err := os.WriteFile(p, out, 0o644); err != nil {
			return nil, 0, err
		}
		return map[string]any{"saved": p, "labels": len(v.Labels), "security": len(v.Security)}, 0, nil
	}
	return nil, 0, usage("usage: i18n set|get")
}

func cmdShow(a *App, args []string) (any, int, error) {
	fs := newFlags("show")
	noOpen := fs.Bool("no-open", false, "print the link instead of opening the browser")
	timeout := fs.Duration("timeout", time.Hour, "overall limit")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	if len(pos) != 1 || (pos[0] != "board" && pos[0] != "security") {
		return nil, 0, usage("usage: show board|security")
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if s.Mode == state.ModeChat {
		return map[string]any{"status": "chat_mode", "message": "The user chose the chat. Use `board --text` or `security scan --text` instead."}, ExitChatMode, nil
	}
	labels := map[string]string{"startTab": pos[0]}
	out, err := ui.Run(contextBackground(), ui.Options{Project: a.Project, Mode: "show", Phase: s.Phase, Title: pos[0], Labels: labels, NoOpen: *noOpen, Timeout: *timeout, Notice: a.Err})
	if err != nil {
		return nil, 0, err
	}
	code := 0
	if out.Status == ui.NotLoaded {
		code = ExitNotLoad
	}
	return map[string]any{"status": out.Status, "browserOpened": out.Opened, "message": out.Message}, code, nil
}

func cmdDone(a *App, args []string) (any, int, error) {
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if !s.AllApproved() {
		return nil, 0, errors.New("the four documents are not all approved yet")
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
		return map[string]any{"finished": false, "fail": b.Fail, "pending": b.Pending, "problems": b.Problems},
			0, errors.New("the product is not finished: a test fails or a requirement has no passing test. Explain it in plain words and keep working")
	}
	if _, err := state.Update(a.Project, func(s *state.State) error { s.Phase = "done"; return nil }); err != nil {
		return nil, 0, err
	}
	return map[string]any{"finished": true, "next": "Ask the user whether they want to see the results. If yes, run `show board` (or `board --text` in chat mode) and the security report."}, 0, nil
}

func cmdDoctor(a *App, args []string) (any, int, error) {
	r := doctor.Run(a.Project)
	if !r.OK {
		return r, ExitFail, nil
	}
	return r, 0, nil
}

func cmdTransparency(a *App, args []string) (any, int, error) {
	return map[string]any{
		"writes": []map[string]string{
			{"path": ".assistantengineer/state.json", "why": "your progress: language, answers, phase, approvals (a .bak copy and a short-lived .lock file sit beside it)"},
			{"path": ".assistantengineer/results.json", "why": "test results used by the board"},
			{"path": ".assistantengineer/security.json", "why": "the reviewer's notes for the security report"},
			{"path": ".assistantengineer/i18n.json", "why": "the interface texts in your language"},
			{"path": "requirements/BRS.md, StRS.md, SyRS.md, SRS.md", "why": "the four requirement documents"},
			{"path": "requirements/diagrams/", "why": "diagram images (SVG and PNG)"},
			{"path": "requirements/export/", "why": "DOCX, ODT or Markdown copies of the documents"},
			{"path": "~/.cache/assistantengineer/<fingerprint>/", "why": "the helper program, compiled on your computer from the plugin's source the first time it runs"},
		},
		"reads":    "only files inside the project folder (the security report reads your source files to look for secrets and never prints them)",
		"network":  "none. The helper never connects to any server. While you answer in the browser it listens on 127.0.0.1 (this computer only) on a random port and rejects every request without the session code.",
		"programs": "the compiler `go` (to build the helper, no downloads) and, to open your browser, xdg-open / open / rundll32",
		"limit":    "The plugin cannot control what your coding agent sends to its own model provider.",
		"verify":   "run `verify` to check the network rules and the file fingerprints yourself",
	}, 0, nil
}

func (a *App) pluginRoot() (string, error) {
	if a.Root != "" {
		return filepath.Abs(a.Root)
	}
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, ".claude-plugin", "plugin.json")); err == nil {
			return d, nil
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return "", errors.New("cannot find the plugin folder; pass --root PATH")
}

func cmdVerify(a *App, args []string) (any, int, error) {
	root, err := a.pluginRoot()
	if err != nil {
		return nil, 0, err
	}
	net, nfiles, err := audit.ScanNetwork(root)
	if err != nil {
		return nil, 0, err
	}
	bins, nall, err := audit.ScanBinaries(root)
	if err != nil {
		return nil, 0, err
	}
	if net == nil {
		net = []audit.Finding{}
	}
	if bins == nil {
		bins = []audit.Finding{}
	}
	res := map[string]any{"root": root, "goFilesChecked": nfiles, "filesChecked": nall, "network": net, "binaries": bins}
	ok := len(net) == 0 && len(bins) == 0
	if sums, problems, serr := audit.Verify(root); serr != nil {
		res["fingerprints"] = map[string]any{"checked": false, "reason": serr.Error()}
	} else {
		res["fingerprints"] = map[string]any{"checked": true, "ok": sums, "problems": problems}
		ok = ok && sums
	}
	res["ok"] = ok
	if !ok {
		return res, ExitFail, nil
	}
	return res, 0, nil
}

func cmdChecksums(a *App, args []string) (any, int, error) {
	fs := newFlags("checksums")
	write := fs.Bool("write", false, "write SHA256SUMS in the plugin folder")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	root, err := a.pluginRoot()
	if err != nil {
		return nil, 0, err
	}
	lines, err := audit.Checksums(root)
	if err != nil {
		return nil, 0, err
	}
	if *write {
		if err := os.WriteFile(filepath.Join(root, audit.SumsFile), []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
			return nil, 0, err
		}
		return map[string]any{"written": filepath.Join(root, audit.SumsFile), "files": len(lines)}, 0, nil
	}
	return plainText(strings.Join(lines, "\n")), 0, nil
}

func cmdTemplate(a *App, args []string) (any, int, error) {
	if len(args) != 1 {
		return nil, 0, usage("usage: template brs|strs|syrs|srs")
	}
	p, err := phaseArg(args[0])
	if err != nil {
		return nil, 0, err
	}
	b, err := assistantengineer.Templates.ReadFile("templates/" + docName(p) + ".md")
	if err != nil {
		return nil, 0, err
	}
	return plainText(string(b)), 0, nil
}

func cmdHook(a *App, args []string) (any, int, error) {
	if len(args) == 0 || args[0] != "session-start" {
		return nil, 0, usage("usage: hook session-start")
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, nil // not a project of ours: say nothing
	}
	msg := fmt.Sprintf("assistantengineer: this folder has a requirements project in progress (phase %s, %d question(s) waiting). Offer to resume with /assistantengineer:start. Reply to the user in their language (%s).", s.Phase, len(s.Unanswered()), orDash(s.Language))
	return map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "SessionStart", "additionalContext": msg}}, 0, nil
}

func cmdVersion(a *App, args []string) (any, int, error) {
	return map[string]any{"version": Version}, 0, nil
}

func contextBackground() context.Context { return context.Background() }
