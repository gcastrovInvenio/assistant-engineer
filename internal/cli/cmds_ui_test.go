package cli

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
	"assistantengineer/internal/ui"
)

func fakePage(t *testing.T, dir string) {
	t.Helper()
	b, _ := json.Marshal(ui.Info{Port: 4242, PID: 1, Heartbeat: time.Now().UTC().Format(time.RFC3339), Link: "tok123"})
	if err := os.WriteFile(ui.InfoPath(dir), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

// SwR-102, SwR-107: with a running page, publish returns the link and marks the round as shown.
func TestPublishWithAPageReturnsTheLink(t *testing.T) {
	t.Setenv("AE_UI", "")
	dir := sizedProject(t)
	fakePage(t, dir)
	must2(t, dir, twoQuestions, "questions", "add")
	pub := must(t, dir, "questions", "publish")
	if pub["ui"] != "ready" || pub["url"] != "http://127.0.0.1:4242/?t=tok123" {
		t.Fatalf("publish gives the link: %v", pub)
	}
	if st, _ := questions.Load(dir); !st.Round(1).Shown {
		t.Fatal("the round is marked as shown on the page")
	}
	if !strings.Contains(pub["say"].(string), "end your turn") {
		t.Fatalf("the agent is told to end its turn: %v", pub["say"])
	}
}

// SwR-107: the Stop hook waits for the user and wakes the agent with fixed text only.
func TestStopHook(t *testing.T) {
	t.Setenv("AE_UI", "")
	oldWait, oldPoll := hookWait, hookPoll
	hookWait, hookPoll = 400*time.Millisecond, 20*time.Millisecond
	defer func() { hookWait, hookPoll = oldWait, oldPoll }()
	dir := sizedProject(t)
	hook := func() (int, map[string]any, string) { return run(t, dir, "hook", "stop") }

	if _, _, raw := hook(); strings.TrimSpace(raw) != "" {
		t.Fatalf("with no questions the hook is silent: %q", raw)
	}
	fakePage(t, dir)
	must2(t, dir, twoQuestions, "questions", "add")
	must(t, dir, "questions", "publish")

	// the user answers while the hook waits
	go func() {
		time.Sleep(150 * time.Millisecond)
		must2 := func() {
			questions.Mutate(dir, func(st *questions.Store, _ *state.State) error {
				st.Round(1).Status = questions.Answered
				return nil
			})
		}
		must2()
	}()
	start := time.Now()
	_, m, raw := hook()
	if m["decision"] != "block" || !strings.Contains(m["reason"].(string), "answers --round 1") {
		t.Fatalf("an answered round wakes the agent: %s", raw)
	}
	if time.Since(start) < 100*time.Millisecond {
		t.Fatal("the hook waited for the user")
	}
	if strings.Contains(raw, "brs-users") || strings.Contains(raw, "Luna") {
		t.Fatalf("the reason is fixed text: it carries no ids and nothing the user wrote: %s", raw)
	}
	// reading the answers silences it
	must(t, dir, "answers", "--round", "1")
	if _, _, raw := hook(); strings.TrimSpace(raw) != "" {
		t.Fatalf("a round that was read does not wake the agent again: %q", raw)
	}
	// a published round whose page is gone does not make it wait for nothing
	must2t := func(args ...string) { must(t, dir, args...) }
	must2t("questions", "done")
	os.Remove(ui.InfoPath(dir))
	must2(t, dir, "? brs-later short | Later?\ncrucial: z\n", "questions", "add")
	fakePage(t, dir)
	must(t, dir, "questions", "publish")
	os.Remove(ui.InfoPath(dir))
	start = time.Now()
	hook()
	if time.Since(start) > 300*time.Millisecond {
		t.Fatal("without a page the hook returns at once")
	}
	// the timeout ends the wait quietly and leaves the page alone
	fakePage(t, dir)
	_, _, raw = hook()
	if strings.TrimSpace(raw) != "" {
		t.Fatalf("on timeout the hook says nothing: %q", raw)
	}
	if ui.ReadInfo(dir) == nil {
		t.Fatal("the hook never closes the page")
	}
}

// SwR-105: the agent translates the page texts once, and bad translations are refused.
func TestUITexts(t *testing.T) {
	dir := sizedProject(t)
	g := must(t, dir, "ui", "texts", "get")
	if g["texts"].(map[string]any)["submit"] != "Send answers" {
		t.Fatalf("the English catalogue is the default: %v", g["texts"])
	}
	if code, m, _ := runIn(t, dir, `{"submit":"Enviar respuestas","progress":"{n} de {m} respondidas"}`, "ui", "texts", "set"); code != 0 || m["saved"] != float64(2) {
		t.Fatalf("set: %d %v", code, m)
	}
	if g := must(t, dir, "ui", "texts", "get"); g["translated"].(map[string]any)["submit"] != "Enviar respuestas" {
		t.Fatalf("the translation is kept: %v", g)
	}
	for _, bad := range []string{`{"nope":"x"}`, `{"progress":"sin marcas"}`, `[1]`} {
		if code, m, _ := runIn(t, dir, bad, "ui", "texts", "set"); code == 0 || (m != nil && m["fix"] == nil && code != ExitUsage) {
			t.Fatalf("%s must be refused with a fix: %d %v", bad, code, m)
		}
	}
	if code, _, _ := run(t, dir, "ui", "serve"); code != ExitCondition {
		t.Fatalf("the page does not start when AE_UI=off: %d", code)
	}
}
