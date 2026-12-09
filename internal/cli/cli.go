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
)

// Version of the plugin. Kept equal to .claude-plugin/plugin.json by a test.
const Version = "0.1.0"

// Exit codes the skills rely on.
const (
	ExitOK       = 0
	ExitFail     = 1
	ExitUsage    = 2
	ExitClosed   = 3 // the interface was closed before the end
	ExitNotLoad  = 4 // the interface never opened
	ExitChat     = 5 // the user chose to continue in the chat
	ExitTimeout  = 6
	ExitChatMode = 7 // the user answers in the chat: do not open the interface
)

type App struct {
	Out, Err io.Writer
	In       io.Reader
	Project  string
	Root     string
}

type handler func(a *App, args []string) (result any, code int, err error)

type usageError struct{ msg string }

func (e usageError) Error() string { return e.msg }

func usage(f string, a ...any) error { return usageError{fmt.Sprintf(f, a...)} }

var commands map[string]handler

func init() {
	commands = map[string]handler{
		"init": cmdInit, "status": cmdStatus, "set": cmdSet, "size": cmdSize,
		"ask": cmdAsk, "queue": cmdQueue, "next": cmdNext, "answer": cmdAnswer,
		"gate": cmdGate, "lint": cmdLint, "trace": cmdTrace,
		"diagram": cmdDiagram, "export": cmdExport,
		"results": cmdResults, "board": cmdBoard, "security": cmdSecurity, "i18n": cmdI18n,
		"show": cmdShow, "done": cmdDone,
		"doctor": cmdDoctor, "transparency": cmdTransparency, "verify": cmdVerify, "checksums": cmdChecksums,
		"template": cmdTemplate, "hook": cmdHook, "version": cmdVersion,
	}
}

// Main runs one command and returns the process exit code.
func Main(args []string, in io.Reader, out, errw io.Writer) int {
	a := &App{Out: out, Err: errw, In: in, Project: os.Getenv("AE_PROJECT_DIR"), Root: os.Getenv("AE_ROOT")}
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
	res, code, err := h(a, args[1:])
	if err != nil {
		var ue usageError
		if errors.As(err, &ue) {
			return a.fail(ExitUsage, err)
		}
		if res != nil {
			a.emit(map[string]any{"error": err.Error(), "detail": res})
			return ExitFail
		}
		return a.fail(ExitFail, err)
	}
	if s, ok := res.(plainText); ok {
		fmt.Fprintln(out, string(s))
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

func (a *App) fail(code int, err error) int {
	a.emit(map[string]any{"error": err.Error()})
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
to the internet; the interface listens only on 127.0.0.1.
`
}

func (a *App) readFileOrStdin(path string) ([]byte, error) {
	if path == "" || path == "-" {
		return io.ReadAll(io.LimitReader(a.In, 4<<20))
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(a.Project, path)
	}
	return os.ReadFile(path)
}
