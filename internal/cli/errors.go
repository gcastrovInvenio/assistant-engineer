package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Exit codes (SRS section 3.1). Every command prints JSON; the code tells the
// agent what kind of answer it is.
const (
	ExitOK        = 0
	ExitUsage     = 2 // wrong command or options
	ExitAuth      = 3 // needs the user's authorization first
	ExitLanguage  = 4 // the user has not chosen a language yet
	ExitCondition = 5 // a condition is not met (locked phase, product not finished, documents not approved...)
	ExitInternal  = 6 // internal error: nothing changed; tell the user one calm sentence and carry on
)

// coded is an error that carries its exit code and a machine-readable reason.
type coded struct {
	code   int
	reason string
	msg    string
	extra  map[string]any
}

func (e *coded) Error() string { return e.msg }

func (e *coded) with(k string, v any) *coded {
	if e.extra == nil {
		e.extra = map[string]any{}
	}
	e.extra[k] = v
	return e
}

// refuse is exit 5: the request is understood but a condition is not met.
func refuse(reason, format string, a ...any) *coded {
	return &coded{code: ExitCondition, reason: reason, msg: fmt.Sprintf(format, a...)}
}

// needAuth is exit 3: the user must authorize first.
func needAuth(reason, format string, a ...any) *coded {
	return &coded{code: ExitAuth, reason: reason, msg: fmt.Sprintf(format, a...)}
}

// fix tells the agent what to do next. It is never meant for the user.
func (e *coded) fix(text string) *coded { return e.with("fix", text) }

func needLanguage() *coded {
	return &coded{code: ExitLanguage, reason: "language-not-chosen",
		msg:   "The user has not chosen a language yet. Ask which language they want, then run `set language <code>`.",
		extra: map[string]any{"fix": "Ask the user which language they want with a form question, then run `init --language <code>` or `set language <code>`."}}
}

func asCoded(err error) (*coded, bool) {
	var c *coded
	if errors.As(err, &c) {
		return c, true
	}
	return nil, false
}

// scrub removes details of the user's computer from a message (SwR-061).
func (a *App) scrub(msg string) string {
	if a.Project != "" {
		msg = strings.ReplaceAll(msg, a.Project, "<project>")
	}
	if h, err := os.UserHomeDir(); err == nil && h != "" {
		msg = strings.ReplaceAll(msg, h, "~")
	}
	return msg
}

// inProject resolves a path to its absolute form and refuses it when it lies
// outside the project folder, symbolic links included (SwR-055).
func (a *App) inProject(path string) (string, error) {
	if path == "" {
		return "", usage("a path is required")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(a.Project, path)
	}
	path = filepath.Clean(path)
	root, err := filepath.EvalSymlinks(a.Project)
	if err != nil {
		root = a.Project
	}
	// resolve the deepest existing ancestor, so links in the middle are followed
	probe, rest := path, ""
	for {
		if r, err := filepath.EvalSymlinks(probe); err == nil {
			probe = filepath.Join(r, rest)
			break
		}
		parent := filepath.Dir(probe)
		if parent == probe {
			break
		}
		rest = filepath.Join(filepath.Base(probe), rest)
		probe = parent
	}
	rel, err := filepath.Rel(root, probe)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", refuse("path-outside-project", "The path %s is outside the project folder; the plugin only reads and writes inside it.", filepath.Base(path))
	}
	return path, nil
}
