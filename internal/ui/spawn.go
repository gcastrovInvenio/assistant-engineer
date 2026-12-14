package ui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"
)

// Ensure makes sure a page is running for the project and returns the link to
// show the user. The server is a separate process, so it keeps running after
// the command that started it has ended.
func Ensure(project string) (string, error) {
	if i := ReadInfo(project); i != nil {
		return linkURL(i), nil
	}
	if err := spawn(project); err != nil {
		return "", err
	}
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		if i := ReadInfo(project); i != nil {
			return linkURL(i), nil
		}
		time.Sleep(100 * time.Millisecond)
	}
	return "", errors.New("the page did not start")
}

func linkURL(i *Info) string {
	return fmt.Sprintf("http://127.0.0.1:%d/?t=%s", i.Port, i.Link)
}

// spawn starts `assistantengineer --dir <project> ui serve` detached from the
// caller (its own session, no terminal), so ending the agent's command does not
// end the page.
func spawn(project string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer devnull.Close()
	attr := &os.ProcAttr{Files: []*os.File{devnull, devnull, devnull}}
	var p *os.Process
	if runtime.GOOS == "windows" {
		p, err = os.StartProcess(exe, []string{exe, "--dir", project, "ui", "serve"}, attr)
	} else {
		sh, lerr := exec.LookPath("sh")
		if lerr != nil {
			return lerr
		}
		script := `if command -v setsid >/dev/null 2>&1; then setsid nohup "$0" "$@" >/dev/null 2>&1 & else nohup "$0" "$@" >/dev/null 2>&1 & fi`
		p, err = os.StartProcess(sh, []string{"sh", "-c", script, exe, "--dir", project, "ui", "serve"}, attr)
	}
	if err != nil {
		return err
	}
	go func() { _, _ = p.Wait() }() // reap the short-lived shell
	return nil
}

// Serve is `ui serve`: run the page until it is finished or idle. It opens the
// browser once, with a token of its own.
func Serve(project string) error {
	s, err := New(project)
	if err != nil {
		return err
	}
	s.NoOpen = os.Getenv("AE_NO_OPEN") != ""
	go func() {
		time.Sleep(300 * time.Millisecond) // after ui.json is written
		if !s.NoOpen {
			openBrowser(s.OpenURL())
		}
	}()
	return s.Run()
}

func openBrowser(url string) {
	var name string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		name, args = "open", []string{url}
	case "windows":
		name, args = "rundll32", []string{"url.dll,FileProtocolHandler", url}
	default:
		name, args = "xdg-open", []string{url}
	}
	path, err := exec.LookPath(name)
	if err != nil {
		return // the agent also shows the link
	}
	devnull, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		return
	}
	defer devnull.Close()
	if p, err := os.StartProcess(path, append([]string{name}, args...), &os.ProcAttr{Files: []*os.File{devnull, devnull, devnull}}); err == nil {
		go func() { _, _ = p.Wait() }()
	}
}
