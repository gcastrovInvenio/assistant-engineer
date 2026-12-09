// Package doctor checks that the computer has what the plugin needs and says
// so in plain words (StR-31). It only looks; it never installs anything.
package doctor

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"assistantengineer/internal/state"
)

type Check struct {
	ID       string `json:"id"`
	OK       bool   `json:"ok"`
	Required bool   `json:"required"`
	Detail   string `json:"detail"`
	Plain    string `json:"plain"` // what to tell the user if it fails
}

type Report struct {
	OK     bool    `json:"ok"`
	Checks []Check `json:"checks"`
}

// MinGo is the oldest Go toolchain that can build the plugin.
const MinGo = "1.22"

// Run inspects the environment for a project folder.
func Run(project string) *Report {
	r := &Report{OK: true}
	add := func(c Check) {
		if c.Required && !c.OK {
			r.OK = false
		}
		r.Checks = append(r.Checks, c)
	}
	add(Check{ID: "go", OK: true, Required: true, Detail: runtime.Version() + " (built this helper; minimum go" + MinGo + ")"})

	// the project folder must be writable: that is where progress is saved
	dir := filepath.Join(project, state.Dir)
	werr := os.MkdirAll(dir, 0o755)
	if werr == nil {
		f, err := os.CreateTemp(dir, "probe-*")
		if err == nil {
			f.Close()
			os.Remove(f.Name())
		}
		werr = err
	}
	c := Check{ID: "project-folder-writable", OK: werr == nil, Required: true, Detail: project,
		Plain: "The plugin cannot save your progress in this folder. Choose a folder you can write to."}
	if werr != nil {
		c.Detail = werr.Error()
	}
	add(c)

	opener := map[string]string{"linux": "xdg-open", "darwin": "open", "windows": "rundll32"}[runtime.GOOS]
	_, err := exec.LookPath(opener)
	oc := Check{ID: "browser-opener", OK: err == nil, Required: false, Detail: opener,
		Plain: "The plugin cannot open your browser by itself here. It can show you a link to open, or you can answer in the chat."}
	if opener == "" {
		oc.Detail = "unknown system"
	}
	add(oc)
	add(Check{ID: "export", OK: true, Required: false, Detail: "DOCX, ODT and Markdown are written by the plugin itself; nothing else is needed"})
	return r
}

// MissingTools lists, in plain words, what an installation would add.
func (r *Report) MissingTools() []string {
	out := []string{}
	for _, c := range r.Checks {
		if c.Required && !c.OK {
			out = append(out, c.ID+": "+c.Plain)
		}
	}
	return out
}
