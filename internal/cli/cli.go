// Package cli is the command line of the helper program. Every command prints
// one JSON document, so the agent can read the result without guessing, and
// uses exit codes the skills know about.
package cli

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// Version of the plugin. Kept equal to .claude-plugin/plugin.json by a test.
const Version = "0.2.0"

type App struct {
	Out, Err io.Writer
	In       io.Reader
	Project  string
	Root     string
	NoUI     bool // AE_UI=off: never start the local page (tests, sandboxes)
}

type handler func(a *App, args []string) (result any, code int, err error)

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usage(f string, a ...any) error { return usageError{fmt.Sprintf(f, a...)} }

var commands map[string]handler

func init() {
	commands = map[string]handler{
		"init": cmdInit, "status": cmdStatus, "set": cmdSet, "classify": cmdClassify, "confirm": cmdConfirm,
		"questions": cmdQuestions, "ui": cmdUI, "mcp": cmdMCP, "answers": cmdAnswers, "next": cmdNext, "answer": cmdAnswer,
		"check": cmdCheck, "attest": cmdAttest, "request": cmdRequest, "approve": cmdApprove, "open": cmdOpen,
		"generate": cmdGenerate, "decision": cmdDecision, "reference": cmdReference,
		"context": cmdContext, "readme": cmdReadme, "build": cmdBuild, "done": cmdDone,
		"board": cmdBoard, "report": cmdReport, "results": cmdResults,
		"lint": cmdLint, "trace": cmdTrace, "diagram": cmdDiagram, "export": cmdExport,
		"doctor": cmdDoctor, "transparency": cmdTransparency, "verify": cmdVerify, "checksums": cmdChecksums,
		"template": cmdTemplate, "hook": cmdHook, "version": cmdVersion,
	}
}

// Main runs one command and returns the process exit code.
func Main(args []string, in io.Reader, out, errw io.Writer) int {
	a := &App{Out: out, Err: errw, In: in, Project: os.Getenv("AE_PROJECT_DIR"), Root: os.Getenv("AE_ROOT"), NoUI: os.Getenv("AE_UI") == "off"}
	for len(args) > 0 && strings.HasPrefix(args[0], "--") {
		switch {
		case args[0] == "--dir" && len(args) > 1:
			a.Project, args = args[1], args[2:]
		case args[0] == "--root" && len(args) > 1:
			a.Root, args = args[1], args[2:]
		default:
			return a.fail(ExitUsage, usage("unknown option %s before the command", args[0]))
		}
	}
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		fmt.Fprint(out, helpText())
		return ExitOK
	}
	if a.Project == "" {
		a.Project, _ = os.Getwd()
	}
	a.Project, _ = filepath.Abs(a.Project)
	h, ok := commands[args[0]]
	if !ok {
		return a.fail(ExitUsage, usage("unknown command %q; run `help` to list them", args[0]))
	}
	return a.run(h, args[1:])
}

// run executes a handler, turning every error and every panic into a JSON
// answer with the right exit code and no detail about the user's computer.
func (a *App) run(h handler, args []string) (code int) {
	defer func() {
		if r := recover(); r != nil {
			a.emit(map[string]any{"error": "Something went wrong inside the plugin. Your progress is saved.", "reason": "internal-error",
				"alternative": "Your progress is saved. You can export Markdown (`export --format md`)."})
			code = ExitInternal
		}
	}()
	res, code, err := h(a, args)
	if err != nil {
		var ue usageError
		switch {
		case errors.As(err, &ue):
			return a.fail(ExitUsage, err)
		}
		if c, ok := asCoded(err); ok {
			out := map[string]any{"error": a.scrub(c.msg), "reason": c.reason}
			for k, v := range c.extra {
				out[k] = v
			}
			if _, ok := out["fix"]; !ok {
				out["fix"] = genericFix
			}
			a.emit(out)
			return c.code
		}
		a.emit(map[string]any{"error": a.scrub(err.Error()), "reason": "internal-error",
			"alternative": "Your progress is saved. You can export Markdown (`export --format md`)."})
		return ExitInternal
	}
	if s, ok := res.(plainText); ok {
		_, _ = fmt.Fprintln(a.Out, string(s))
		return code
	}
	if res != nil {
		a.emit(res)
	}
	return code
}

// plainText is printed as is (used by --text outputs).
type plainText string

func (a *App) emit(v any) {
	enc := json.NewEncoder(a.Out)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

// genericFix is added to every refusal that has no specific next step. The text
// of a refusal is for the agent only; the user must never see it.
const genericFix = "This message is for you, not for the user. Resolve the cause yourself; if something is missing, ask the user for it in plain words with a form question. Never quote this message or its reason to the user."

func (a *App) fail(code int, err error) int {
	a.emit(map[string]any{"error": err.Error(), "fix": genericFix})
	return code
}

// newFlags builds a flag set that never prints on its own.
func newFlags(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	return fs
}

// parseFlags accepts flags before or after the positional arguments.
func parseFlags(fs *flag.FlagSet, args []string) ([]string, error) {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		s := args[i]
		if s == "--" {
			pos = append(pos, args[i+1:]...)
			break
		}
		if !strings.HasPrefix(s, "-") || s == "-" {
			pos = append(pos, s)
			continue
		}
		flags = append(flags, s)
		name := strings.TrimLeft(s, "-")
		if strings.Contains(name, "=") {
			continue
		}
		if f := fs.Lookup(name); f != nil {
			if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); !ok || !bf.IsBoolFlag() {
				if i+1 < len(args) {
					i++
					flags = append(flags, args[i])
				}
			}
		}
	}
	if err := fs.Parse(flags); err != nil {
		return nil, usage("%v", err)
	}
	return pos, nil
}

func helpText() string {
	var names []string
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	return "assistantengineer " + Version + `

Helper program of the assistantengineer plugin. Every command prints JSON.
Usage: assistantengineer [--dir PROJECT] [--root PLUGIN_ROOT] <command> [options]

Commands: ` + strings.Join(names, ", ") + `

The skills of the plugin explain when to use each one. Nothing here connects
to the internet. Only the question page opens a port, on 127.0.0.1, while
questions are open (command: ui).
`
}

func (a *App) readFileOrStdin(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(io.LimitReader(a.In, 4<<20))
	}
	p, err := a.inProject(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

func nowSeconds() string { return time.Now().UTC().Format(time.RFC3339) }
