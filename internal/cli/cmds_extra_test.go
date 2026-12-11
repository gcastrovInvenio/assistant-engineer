package cli

import (
	"strings"
	"testing"
	"time"
)

func TestSensitiveDataWarning(t *testing.T) { // SwR-014
	dir := t.TempDir()
	must(t, dir, "init")
	m := must(t, dir, "classify", "--months", "2", "--signals", "sensitive-data")
	w, _ := m["warning"].(string)
	if !strings.Contains(w, "Personal data") || !strings.Contains(w, "Do not add law text") {
		t.Fatalf("warning missing or without the no-invented-law rule: %v", m)
	}
	m = must(t, dir, "classify", "--months", "2")
	if _, has := m["warning"]; has {
		t.Fatal("no warning without personal data")
	}
}

func TestTransparencyListsWhatIsWritten(t *testing.T) { // SwR-056
	dir := t.TempDir()
	m := must(t, dir, "transparency")
	for _, k := range []string{"writes", "reads", "network", "programs", "limit", "verify"} {
		if _, ok := m[k]; !ok {
			t.Errorf("transparency lacks %q", k)
		}
	}
	if !strings.Contains(m["network"].(string), "never opens a port") {
		t.Error("the absence of any listener must be stated")
	}
	if !strings.Contains(m["limit"].(string), "model provider") {
		t.Error("the limit about the model provider must be stated")
	}
}

func TestVerifyReportsNetworkAndBinaries(t *testing.T) { // SwR-057
	t.Setenv("AE_ROOT", repoRoot(t))
	// the fingerprint list is rewritten only when releasing, so while developing
	// "ok" may be false for that reason alone; network and binaries must be clean
	_, m, raw := run(t, t.TempDir(), "verify")
	if m == nil || len(m["binaries"].([]any)) != 0 || len(m["network"].([]any)) != 0 {
		t.Fatalf("the shipped source must verify clean: %s", raw)
	}
	if _, ok := m["fingerprints"].(map[string]any); !ok {
		t.Fatal("fingerprint state must always be reported")
	}
}

func TestDoctorReportsEnvironment(t *testing.T) { // SwR-004
	t.Setenv("AE_NO_OPEN", "")
	m := must(t, t.TempDir(), "doctor")
	ids := map[string]bool{}
	for _, c := range m["checks"].([]any) {
		c := c.(map[string]any)
		ids[c["id"].(string)] = true
		if c["ok"] == false && c["plain"].(string) == "" {
			t.Errorf("a failing check needs a plain-language explanation: %v", c)
		}
	}
	for _, id := range []string{"go", "project-folder-writable"} {
		if !ids[id] {
			t.Errorf("doctor lacks check %s", id)
		}
	}
}

func TestSessionStartHook(t *testing.T) {
	dir := t.TempDir()
	if code, _, raw := run(t, dir, "hook", "session-start"); code != 0 || strings.TrimSpace(raw) != "" {
		t.Fatalf("outside a project the hook must stay silent: %d %q", code, raw)
	}
	must(t, dir, "init")
	must(t, dir, "set", "language", "es")
	_, _, raw := run(t, dir, "hook", "session-start")
	if !strings.Contains(raw, "SessionStart") || !strings.Contains(raw, "/assistantengineer:start") || !strings.Contains(raw, "(es)") {
		t.Fatalf("inside a project the hook must remind the agent: %s", raw)
	}
}

// SwR-091: the note names the launcher, so a host without a plugin-folder variable can find it.
func TestSessionStartHookNamesTheLauncher(t *testing.T) { // SwR-091
	t.Setenv("AE_ROOT", "/opt/plugins/assistantengineer")
	dir := t.TempDir()
	must(t, dir, "init")
	_, _, raw := run(t, dir, "hook", "session-start")
	if !strings.Contains(raw, "/opt/plugins/assistantengineer/launcher/ae") {
		t.Fatalf("the hook note must carry the launcher path: %s", raw)
	}
}

func TestSpeedTargets(t *testing.T) {
	dir := t.TempDir()
	must(t, dir, "init")
	start := time.Now()
	for i := 0; i < 20; i++ {
		must(t, dir, "set", "project", "Velas")
		must(t, dir, "status")
	}
	if per := time.Since(start) / 40; per > 100*time.Millisecond {
		t.Errorf("a state read or write takes %v, target is 100 ms", per)
	}
	write(t, dir, "d.txt", "a: Customer | pays\nb: Shop\nc: Bank\na -> b: order\nb -> c: charge\n")
	start = time.Now()
	must(t, dir, "diagram", "--file", "d.txt", "--out", "d")
	if d := time.Since(start); d > time.Second {
		t.Errorf("a diagram takes %v, target is 1 s", d)
	}
	write(t, dir, "requirements/SRS.md", srsDoc)
	start = time.Now()
	must(t, dir, "export", "srs", "--format", "docx")
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("an export takes %v, target is 5 s", d)
	}
}
