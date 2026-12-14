package cli

import (
	"encoding/json"
	"fmt"
	"time"

	"assistantengineer/internal/form"
	"assistantengineer/internal/mcp"
	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
	"assistantengineer/internal/ui"
)

// hookWait is how long the Stop hook waits for the user. It stays below the
// hook's own timeout (600 s) so the hook ends cleanly.
var hookWait = 590 * time.Second

// hookPoll is how often the Stop hook looks at the store.
var hookPoll = time.Second

// hookStop waits while the user answers on the page and, once they send the
// round, tells the agent to read it. The text is fixed: it never carries
// anything the user wrote. The page is never closed here.
func hookStop(a *App) (any, int, error) {
	found := state.FindProjects(a.Project)
	if len(found) == 0 {
		return nil, 0, nil
	}
	dir := found[0].Dir
	deadline := time.Now().Add(hookWait)
	for {
		st, _ := questions.Load(dir)
		if r := st.Current(); r != nil {
			if r.Status == questions.Answered {
				return map[string]any{"decision": "block", "reason": fmt.Sprintf("The user sent round %d on the question page. Run `answers --round %d` to read the answers (they are already saved), then continue.", r.N, r.N)}, 0, nil
			}
			if !(r.Status == questions.Published && r.Shown) {
				return nil, 0, nil // nothing is waiting for the user
			}
		} else {
			return nil, 0, nil
		}
		if ui.ReadInfo(dir) == nil {
			return nil, 0, nil // the page is gone: do not wait for nothing
		}
		if time.Now().After(deadline) {
			return nil, 0, nil
		}
		time.Sleep(hookPoll)
	}
}

func cmdUI(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: ui serve | ui texts get | ui texts set")
	}
	switch args[0] {
	case "serve":
		if a.NoUI {
			return nil, 0, refuse("ui-off", "The page is turned off (AE_UI=off).").fix("Ask the questions in the chat.")
		}
		if err := ui.Serve(a.Project); err != nil {
			return nil, 0, err
		}
		return nil, 0, nil
	case "texts":
		if len(args) < 2 {
			return nil, 0, usage("usage: ui texts get | ui texts set")
		}
		switch args[1] {
		case "get":
			return map[string]any{"texts": form.DefaultTexts(), "translated": ui.LoadConfig(a.Project).Texts,
				"how": "Translate the values into the user's language, keep every {marker}, and send the JSON object with `ui texts set` once per project."}, 0, nil
		case "set":
			fs := newFlags("ui texts set")
			file := fs.String("file", "-", "JSON object with the translated texts, or - for standard input")
			if _, err := parseFlags(fs, args[2:]); err != nil {
				return nil, 0, err
			}
			b, err := a.readFileOrStdin(*file)
			if err != nil {
				return nil, 0, err
			}
			var in map[string]string
			if err := json.Unmarshal(b, &in); err != nil {
				return nil, 0, usage("the texts must be a JSON object of strings")
			}
			if err := ui.SetTexts(a.Project, in); err != nil {
				return nil, 0, refuse("invalid-texts", "%s", err.Error()).fix("Use only the keys of `ui texts get`, keep every {marker}, and keep each text under 300 characters.")
			}
			return map[string]any{"ok": true, "saved": len(in)}, 0, nil
		}
	}
	return nil, 0, usage("usage: ui serve | ui texts get | ui texts set")
}

// cmdMCP is `mcp`: the notice-only server Claude Code starts for the plugin.
func cmdMCP(a *App, args []string) (any, int, error) {
	dir := a.Project
	if err := mcp.Serve(a.In, a.Out, dir); err != nil {
		return nil, 0, err
	}
	return nil, 0, nil
}
