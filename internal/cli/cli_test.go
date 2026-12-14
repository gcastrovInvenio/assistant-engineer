package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"assistantengineer"
	"assistantengineer/internal/gate"
	"assistantengineer/internal/state"
)

func run(t *testing.T, dir string, args ...string) (int, map[string]any, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Main(append([]string{"--dir", dir}, args...), strings.NewReader(""), &out, &errb)
	var m map[string]any
	_ = json.Unmarshal(out.Bytes(), &m)
	return code, m, out.String()
}

func runStdin(t *testing.T, dir, stdin string, args ...string) (int, map[string]any, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := Main(append([]string{"--dir", dir}, args...), strings.NewReader(stdin), &out, &errb)
	var m map[string]any
	_ = json.Unmarshal(out.Bytes(), &m)
	return code, m, out.String()
}

func must(t *testing.T, dir string, args ...string) map[string]any {
	t.Helper()
	code, m, raw := run(t, dir, args...)
	if code != 0 {
		t.Fatalf("%v failed (%d): %s", args, code, raw)
	}
	return m
}

func write(t *testing.T, dir, rel, body string) {
	t.Helper()
	p := filepath.Join(dir, rel)
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func questionsJSON(n int, phase string) string {
	var qs []string
	for i := 1; i <= n; i++ {
		qs = append(qs, fmt.Sprintf(`{"id":"%s-q%d","text":"Question %d?","crucial":"decides the architecture","type":"single","options":[{"value":"a","label":"A"},{"value":"b","label":"B"}]}`, phase, i, i))
	}
	return `{"phase":"` + phase + `","questions":[` + strings.Join(qs, ",") + `]}`
}

const (
	brsDoc  = "# BRS\n- **BR-01** (Must) The shop owner needs to sell candles online to reach customers.\n"
	strsDoc = "# StRS\n- **StR-01** (Must) The customer needs to pay for a candle without leaving the shop page.\n  - Trace: BR-01\n"
	syrsDoc = "# SyRS\n- **SyR-01** (Must) The system shall take card payments within 5 seconds.\n  - Trace: StR-01\n"
	srsDoc  = "# SRS\n- **SwR-01** (Must) The software shall charge the card when the customer pays.\n  - Trace: SyR-01\n  - Acceptance:\n    - Given a cart with one candle, when the customer pays, then the card is charged once.\n"
)

func attestAll(t *testing.T, dir, phase string) {
	t.Helper()
	cl, err := gate.LoadChecklist(phase)
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range cl.Items {
		if it.Kind == "agent" {
			must(t, dir, "attest", phase, it.ID, "pass", "--note", "checked in test")
		}
	}
}

const testsJSON = `{"tests":[{"id":"T1","name":"charge","covers":["SwR-01"]}]}`

func TestFullLifecycle(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AE_NO_OPEN", "1")

	if _, m, _ := run(t, dir, "status"); m["initialised"] != false {
		t.Fatal("status before init must say so")
	}
	must(t, dir, "init")
	must(t, dir, "set", "language", "es")
	must(t, dir, "set", "project", "Velas")
	must(t, dir, "set", "idea", "Vender velas por internet")

	// size and budget: the size stays empty until the user confirms it
	m := must(t, dir, "classify", "--months", "2")
	if m["size"] != "small" || m["questionsPerPhase"].(float64) != 7 {
		t.Fatalf("%v", m)
	}
	if st := must(t, dir, "status"); st["size"] != nil || st["sizeProposed"] != "small" {
		t.Fatalf("size is null until confirmed: %v", st)
	}
	must(t, dir, "confirm", "size")

	// the limit is enforced when queueing questions
	f8 := filepath.Join(dir, "q8.json")
	os.WriteFile(f8, []byte(compact(questionsJSON(8, "brs"))), 0o644)
	if code, _, raw := run(t, dir, "questions", "add", "--publish", "--file", f8); code != ExitCondition || !strings.Contains(raw, "limit-reached") {
		t.Fatalf("8 questions in a small project must hit the limit: %d %s", code, raw)
	}
	f7 := filepath.Join(dir, "q7.json")
	os.WriteFile(f7, []byte(compact(questionsJSON(7, "brs"))), 0o644)
	must(t, dir, "questions", "add", "--publish", "--file", f7)

	// the questions go to the chat
	n := must(t, dir, "next")
	if n["done"] != false || n["question"].(map[string]any)["id"] != "brs-q1" {
		t.Fatalf("%v", n)
	}
	must(t, dir, "answer", "set", "--id", "brs-q1", "--value", `"a"`)
	if code, _, _ := run(t, dir, "answer", "set", "--id", "brs-q2", "--value", `"zzz"`); code == 0 {
		t.Fatal("an option that does not exist must be refused")
	}
	// delegation
	must(t, dir, "answer", "delegate", "--id", "brs-q2")
	if st := must(t, dir, "status"); len(st["delegatedPending"].([]any)) != 1 {
		t.Fatalf("delegation must be pending: %v", st)
	}
	must(t, dir, "answer", "set", "--id", "brs-q2", "--value", `"b"`, "--delegated")
	s, _ := state.Load(dir)
	if _, a := s.FindAnswer("brs-q2"); a.Source != state.SourceDelegated || a.Value != "b" {
		t.Fatalf("a delegated answer keeps its origin once the agent chose: %+v", a)
	}

	// phases cannot be skipped
	if code, _, _ := run(t, dir, "open", "syrs"); code != ExitCondition {
		t.Fatal("syrs is locked")
	}

	// BRS
	write(t, dir, "requirements/BRS.md", brsDoc+"- **BR-02** (Should) The price is por definir.\n")
	_, rep, _ := run(t, dir, "check", "brs")
	if rep["passed"] != false {
		t.Fatal("pending marker must fail the gate")
	}
	write(t, dir, "requirements/BRS.md", brsDoc)
	if code, _, _ := run(t, dir, "request", "brs"); code != ExitCondition {
		t.Fatal("agent items are not attested yet")
	}
	attestAll(t, dir, "brs")
	must(t, dir, "request", "brs")
	if code, _, _ := run(t, dir, "approve", "brs"); code == 0 {
		t.Fatal("approval needs the user's own words")
	}
	m = must(t, dir, "approve", "brs", "--quote", "sí, apruebo")
	if m["currentPhase"] != "strs" {
		t.Fatalf("strs must open: %v", m)
	}

	// StRS, SyRS, SRS
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	for _, p := range []struct{ phase, file, body string }{{"strs", "StRS", strsDoc}, {"syrs", "SyRS", syrsDoc}, {"srs", "SRS", srsDoc}} {
		write(t, dir, "requirements/"+p.file+".md", p.body)
		if p.phase == "srs" {
			write(t, dir, "requirements/tests.json", testsJSON)
		}
		attestAll(t, dir, p.phase)
		must(t, dir, "request", p.phase)
		must(t, dir, "approve", p.phase, "--quote", "ok")
	}
	st := must(t, dir, "status")
	if st["phase"] != "build" {
		t.Fatalf("after the four approvals the phase is build: %v", st["phase"])
	}
	if c := must(t, dir, "context"); c["requirements"] == nil || c["decisions"] == nil {
		t.Fatalf("the building agent gets one context: %v", c)
	}

	// not finished until the tests pass
	if code, _, _ := run(t, dir, "done"); code != ExitCondition {
		t.Fatal("done without results must be refused")
	}
	must(t, dir, "board", "record", "--test", "T1", "--result", "fail", "--plain", "The card is charged twice.")
	if code, _, _ := run(t, dir, "done"); code != ExitCondition {
		t.Fatal("done with a failing test must be refused")
	}
	_, _, txt := run(t, dir, "board", "--text")
	if !strings.Contains(txt, "NOT finished") || !strings.Contains(txt, "charged twice") {
		t.Fatalf("a failing test must be explained in plain words: %s", txt)
	}
	must(t, dir, "board", "record", "--test", "T1", "--result", "pass")
	if code, m, _ := run(t, dir, "done"); code != ExitCondition || reason(m) != "lint-not-configured" {
		t.Fatalf("done with no linter and no decision: %d %v", code, m)
	}
	must(t, dir, "decision", "add", "--topic", "lint", "--description", "Automatic code check", "--options", `[{"name":"none","outcome":"No automatic check"},{"name":"linter","outcome":"Mistakes are flagged as you work"}]`, "--chosen", "none", "--reason", "the user declined")
	m = must(t, dir, "done")
	if m["finished"] != true || !strings.Contains(m["next"].(string), "see the results") { // SwR-042, SwR-044
		t.Fatal(m)
	}
	if st := must(t, dir, "status"); len(st["pendingActions"].([]any)) != 1 || st["pendingActions"].([]any)[0] != "offer-results" {
		t.Fatalf("after done the pending action is offer-results: %v", st["pendingActions"])
	}
	if code, _, _ := run(t, dir, "board", "--text"); code != ExitAuth {
		t.Fatalf("board before results accept needs the user's yes, got %d", code)
	}
	must(t, dir, "results", "accept", "--quote", "sí, quiero verlos")

	// traceability and export in chat mode
	write(t, dir, "requirements/SRS.md", srsDoc+"\n```diagram\na: Customer | pays\nb: Shop\na -> b: order\n```\n")
	m = must(t, dir, "export", "srs", "--format", "docx")
	if _, err := os.Stat(filepath.Join(dir, "requirements/export/SRS.docx")); err != nil {
		t.Fatalf("docx not written: %v %v", err, m)
	}
	if _, _, txt := run(t, dir, "report", "--text"); !strings.Contains(txt, "pending") {
		t.Fatalf("what cannot be checked must be pending: %s", txt)
	}
}

func TestUnknownCommandAndHelp(t *testing.T) {
	var out, errb bytes.Buffer
	if code := Main([]string{"nonsense"}, strings.NewReader(""), &out, &errb); code != ExitUsage {
		t.Fatalf("code %d", code)
	}
	out.Reset()
	if code := Main([]string{"help"}, strings.NewReader(""), &out, &errb); code != 0 || !strings.Contains(out.String(), "Commands:") {
		t.Fatal("help must list commands")
	}
}

func TestTechnicalQuestionNeedsAnalogy(t *testing.T) { // StR-05
	dir := t.TempDir()
	must(t, dir, "init")
	bad := `{"phase":"brs","questions":[{"id":"x","text":"Do you need an API?","type":"single","technical":true,"crucial":"api","options":[{"value":"y","label":"Yes"},{"value":"n","label":"No"}]}]}`
	f := filepath.Join(dir, "q.json")
	os.WriteFile(f, []byte(compact(bad)), 0o644)
	if code, _, raw := run(t, dir, "questions", "add", "--publish", "--file", f); code != ExitCondition || !strings.Contains(raw, "missing-analogy") {
		t.Fatalf("a technical term without analogy must be refused with missing-analogy: %d %s", code, raw)
	}
}

func TestVersionMatchesPluginManifest(t *testing.T) {
	b, err := os.ReadFile("../../.claude-plugin/plugin.json")
	if err != nil {
		t.Skip("manifest not written yet")
	}
	var m struct{ Version string }
	json.Unmarshal(b, &m)
	if m.Version != Version {
		t.Fatalf("plugin.json says %s but the program says %s", m.Version, Version)
	}
	b, err = os.ReadFile("../../.claude-plugin/marketplace.json")
	if err != nil {
		t.Fatal(err)
	}
	var mk struct{ Plugins []struct{ Version string } }
	json.Unmarshal(b, &mk)
	if len(mk.Plugins) != 1 || mk.Plugins[0].Version != Version {
		t.Fatalf("marketplace.json version differs from %s", Version)
	}
}

func TestTemplatesAreEmbeddedAndHaveFields(t *testing.T) {
	for _, n := range []string{"BRS", "StRS", "SyRS", "SRS"} {
		b, err := assistantengineer.Templates.ReadFile("templates/" + n + ".md")
		if err != nil || !strings.Contains(string(b), "{{") {
			t.Errorf("template %s missing or without fields", n)
		}
	}
}

func repoRoot(t *testing.T) string {
	t.Helper()
	wd, _ := os.Getwd()
	return filepath.Join(wd, "..", "..")
}
