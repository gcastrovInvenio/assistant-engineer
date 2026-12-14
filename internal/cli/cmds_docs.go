package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"assistantengineer"
	"assistantengineer/internal/audit"
	"assistantengineer/internal/diagram"
	"assistantengineer/internal/export"
	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/state"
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
		code = ExitCondition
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
		code = ExitCondition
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
	typ := fs.String("type", "", "phases, trace, architecture or tests (built from the project; architecture needs --file)")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	if *out == "" {
		return nil, 0, usage("--out is required, for example requirements/diagrams/flow")
	}
	var text string
	if *typ != "" && *typ != "architecture" {
		var err error
		if text, err = a.diagramText(*typ); err != nil {
			return nil, 0, err
		}
	} else {
		b, err := a.readFileOrStdin(*file)
		if err != nil {
			return nil, 0, err
		}
		text = string(b)
	}
	r, err := diagram.Render(text)
	if err != nil {
		return nil, 0, usage("%v", err)
	}
	base, err := a.inProject(*out)
	if err != nil {
		return nil, 0, err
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
	format := fs.String("format", "", "docx (default), odt or md")
	outDir := fs.String("out", "requirements/export", "output folder")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	askFormat := *format == ""
	if askFormat {
		*format = "docx"
	}
	if *format != "docx" && *format != "odt" && *format != "md" {
		return nil, 0, usage("--format must be docx, odt or md")
	}
	if len(pos) > 1 {
		return nil, 0, usage("usage: export [phase|all] [--format docx|odt|md]")
	}
	var phases []string
	if len(pos) == 0 || pos[0] == "all" {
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
	dst, err := a.inProject(*outDir)
	if err != nil {
		return nil, 0, err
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
	if askFormat {
		res["askFormat"] = "No format was given, so DOCX was written. Ask the user which format they want (DOCX, ODT or Markdown) and export again if they prefer another."
	}
	if fallback {
		res["warning"] = "export-fallback"
		res["notice"] = "At least one document could not be written in the requested format, so Markdown was written instead. Tell the user in plain words; nothing they answered was lost."
	}
	return res, 0, nil
}

func cmdTransparency(a *App, args []string) (any, int, error) {
	return map[string]any{
		"writes": []map[string]string{
			{"path": ".assistantengineer/questions.json", "why": "the question rounds you answer on the page (a .bak copy of the last good version, questions.rejected.json for anything set aside while repairing)"},
			{"path": ".assistantengineer/ui.json", "why": "while the question page runs: its port, process id and an unused one-time link; removed when it stops"},
			{"path": ".assistantengineer/config.json", "why": "your light or dark choice and the translated page texts"},
			{"path": ".assistantengineer/state.json", "why": "your progress: language, answers, phase, approvals (a .bak copy and a short-lived .lock file sit beside it)"},
			{"path": ".assistantengineer/results.json", "why": "test results used by the board"},
			{"path": "requirements/tests.json", "why": "which tests prove each requirement of your product"},
			{"path": ".assistantengineer/security.json", "why": "the reviewer's notes for the security report"},
			{"path": "requirements/BRS.md, StRS.md, SyRS.md, SRS.md", "why": "the four requirement documents"},
			{"path": "requirements/diagrams/", "why": "diagram images (SVG and PNG)"},
			{"path": "requirements/export/", "why": "DOCX, ODT or Markdown copies of the documents"},
			{"path": ".assistantengineer/bin/<fingerprint>/", "why": "the helper program, compiled on your computer from the plugin's source the first time it runs in this project"},
			{"path": ".assistantengineer/bin/scratch/", "why": "temporary files of that compilation (Go's cache and counters); removed as soon as it finishes, so nothing is written in your home folder"},
		},
		"reads":    "only files inside the project folder (the security report reads your source files to look for secrets and never prints them)",
		"network":  "nothing leaves your computer. The only port is the question page, while questions are open: 127.0.0.1 only, a port the system picks, opened with a one-time link; it stops by itself after two idle hours.",
		"programs": "the compiler `go` (to build the helper, no downloads), your browser (opened once to show the question page) and, in the background, the helper itself that serves that page",
		"limit":    "The plugin cannot control what your coding agent sends to its own model provider (the model provider of the agent stays outside its control).",
		"verify":   "the agent can check the network rules and the file fingerprints for you whenever you ask",
	}, 0, nil
}

func (a *App) pluginRoot() (string, error) {
	if a.Root != "" {
		return filepath.Abs(a.Root)
	}
	dir, _ := os.Getwd()
	for d := dir; ; d = filepath.Dir(d) {
		if _, err := os.Stat(filepath.Join(d, "SHA256SUMS")); err == nil {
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
		return res, ExitCondition, nil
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
		return nil, 0, usage("usage: template brs|strs|syrs|srs|ci")
	}
	if args[0] == "ci" {
		b, err := assistantengineer.Templates.ReadFile("templates/ci.yml")
		if err != nil {
			return nil, 0, err
		}
		return plainText(string(b)), 0, nil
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
	if len(args) > 0 && args[0] == "stop" {
		return hookStop(a)
	}
	if len(args) == 0 || args[0] != "session-start" {
		return nil, 0, usage("usage: hook session-start|stop")
	}
	found := state.FindProjects(a.Project)
	if len(found) == 0 {
		return nil, 0, nil // not a project of ours: say nothing
	}
	s, err := state.Load(found[0].Dir)
	if err != nil {
		return nil, 0, nil
	}
	launcher := ""
	if a.Root != "" {
		launcher = fmt.Sprintf(" The helper is run with: sh \"%s/launcher/ae\" --dir <projectDir> <command>.", filepath.ToSlash(a.Root))
	}
	msg := fmt.Sprintf("assistantengineer: there is a requirements project in progress in %s (phase %s, %d question(s) waiting). Offer to resume it: in Claude Code with /assistantengineer:start, elsewhere by following the assistantengineer skill.%s Reply to the user in their language (%s). This note is for you; do not quote it.", found[0].Dir, s.Phase, len(s.Unanswered()), launcher, orDash(s.Language))
	return map[string]any{"hookSpecificOutput": map[string]any{"hookEventName": "SessionStart", "additionalContext": msg}}, 0, nil
}

func cmdVersion(a *App, args []string) (any, int, error) {
	return map[string]any{"version": Version}, 0, nil
}
