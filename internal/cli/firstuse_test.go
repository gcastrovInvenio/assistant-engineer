package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"assistantengineer/internal/gate"
	"assistantengineer/internal/state"
)

func sizeQuestions() string {
	var qs []string
	for _, id := range []string{"size-months", "size-users", "size-architecture", "size-sensitive-data", "size-legal", "size-manual-labor"} {
		qs = append(qs, fmt.Sprintf(`{"id":"%s","text":"Sizing question?","type":"single","options":[{"value":"a","label":"A"},{"value":"b","label":"B"}]}`, id))
	}
	return `{"phase":"brs","questions":[` + strings.Join(qs, ",") + `]}`
}

func TestQueueAndNextRoundTrip(t *testing.T) { // SwR-081
	dir := sizedProject(t)
	must(t, dir, "queue", "--file", queueFile(t, dir, "q.json", questionsJSON(7, "brs")))
	for i := 1; i <= 3; i++ {
		must(t, dir, "answer", "set", "--id", fmt.Sprintf("brs-q%d", i), "--value", `"a"`)
	}
	n := must(t, dir, "next")
	if n["done"] != false || n["question"].(map[string]any)["id"] != "brs-q4" {
		t.Fatalf("next must return the fourth question: %v", n)
	}
	if l := must(t, dir, "answer", "list"); len(l["answers"].([]any)) != 3 {
		t.Fatalf("the three answers are listed so nothing is asked twice: %v", l)
	}
	dup := `{"phase":"brs","questions":[{"id":"x","text":"A?","crucial":"c","type":"short"},{"id":"x","text":"B?","crucial":"c","type":"short"}]}`
	if code, _, _ := run(t, dir, "queue", "--file", queueFile(t, dir, "dup.json", dup)); code == 0 {
		t.Fatal("a repeated id is refused")
	}
}

func TestSizeQuestionsDoNotCountAgainstTheBudget(t *testing.T) { // SwR-082
	dir := project(t)
	must(t, dir, "queue", "--file", queueFile(t, dir, "size.json", sizeQuestions()))
	for _, id := range []string{"size-months", "size-users", "size-architecture", "size-sensitive-data", "size-legal", "size-manual-labor"} {
		must(t, dir, "answer", "set", "--id", id, "--value", `"a"`)
	}
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	must(t, dir, "queue", "--file", queueFile(t, dir, "q.json", questionsJSON(7, "brs")))
	for i := 1; i <= 7; i++ {
		must(t, dir, "answer", "set", "--id", fmt.Sprintf("brs-q%d", i), "--value", `"a"`)
	}
	s, err := state.Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.Asked("brs") != 7 || s.Remaining("brs") != 0 {
		t.Fatalf("13 answers, 6 of them about size: asked %d, remaining %d", s.Asked("brs"), s.Remaining("brs"))
	}
	rep, err := gate.Check(dir, s, "brs")
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range rep.Items {
		if it.ID == "question-budget" && it.Status != "pass" {
			t.Fatalf("the budget check must pass: %+v", it)
		}
	}
	extra := `{"phase":"brs","questions":[{"id":"brs-extra","text":"One more?","crucial":"c","type":"short"}]}`
	if code, m, _ := run(t, dir, "queue", "--file", queueFile(t, dir, "q9.json", extra)); code != ExitCondition || reason(m) != "limit-reached" {
		t.Fatalf("an eighth content question is refused: %d %v", code, m)
	}
}

func TestContentQuestionsNeedConfirmedSize(t *testing.T) { // SwR-082
	dir := project(t)
	code, m, _ := run(t, dir, "queue", "--file", queueFile(t, dir, "q.json", questionsJSON(1, "brs")))
	if code != ExitCondition || reason(m) != "size-not-confirmed" {
		t.Fatalf("a content question before the size is confirmed: %d %v", code, m)
	}
	if code, _, raw := run(t, dir, "queue", "--file", queueFile(t, dir, "size.json", sizeQuestions())); code != 0 {
		t.Fatalf("the sizing questions are always allowed: %s", raw)
	}
	bad := `{"phase":"strs","questions":[{"id":"size-late","text":"Late?","type":"short"}]}`
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	if code, m, _ := run(t, dir, "queue", "--file", queueFile(t, dir, "bad.json", bad)); code != ExitCondition || reason(m) != "invalid-question" {
		t.Fatalf("size- ids belong to the BRS only: %d %v", code, m)
	}
}

func TestRefusalsCarryFix(t *testing.T) { // SwR-083
	dir := project(t)
	for _, args := range [][]string{
		{"queue", "--file", queueFile(t, dir, "q.json", questionsJSON(1, "brs"))},
		{"generate", "syrs"},
		{"approve", "brs", "--quote", "yes"},
		{"nonexistent"},
	} {
		code, m, raw := run(t, dir, args...)
		if code == 0 {
			t.Fatalf("%v should be refused", args)
		}
		if fix, _ := m["fix"].(string); fix == "" {
			t.Errorf("%v: the refusal has no fix: %s", args, raw)
		}
	}
}

func TestInitCreatesSnakeCaseFolder(t *testing.T) { // SwR-084
	parent := t.TempDir()
	m := must(t, parent, "init", "--language", "es", "--name", "Mi Tienda de Velas")
	want := filepath.Join(parent, "mi_tienda_de_velas")
	if m["projectDir"] != want || m["folder"] != "mi_tienda_de_velas" {
		t.Fatalf("the project lives in its own folder: %v", m)
	}
	if _, err := os.Stat(filepath.Join(want, ".assistantengineer", "state.json")); err != nil {
		t.Fatalf("state is written inside the folder: %v", err)
	}
	if _, err := os.Stat(filepath.Join(parent, ".assistantengineer")); err == nil {
		t.Fatal("nothing is written in the parent folder")
	}
	if st := must(t, want, "status"); st["project"] != "Mi Tienda de Velas" || st["language"] != "es" {
		t.Fatalf("name and language are saved: %v", st)
	}
	again := must(t, parent, "init", "--language", "es", "--name", "Mi Tienda de Velas")
	if again["folder"] != "mi_tienda_de_velas" {
		t.Fatalf("the same project is reused: %v", again)
	}
	other := must(t, parent, "init", "--language", "es", "--name", "Mi tienda de velas!")
	if other["folder"] != "mi_tienda_de_velas_2" {
		t.Fatalf("another project with the same folder name gets a suffix: %v", other)
	}
}

func TestStatusListsProjectsInSubfolders(t *testing.T) { // SwR-085
	parent := t.TempDir()
	must(t, parent, "init", "--language", "es", "--name", "Mi Tienda de Velas")
	st := must(t, parent, "status")
	if st["initialised"] != false {
		t.Fatalf("the parent folder is not a project: %v", st)
	}
	ps, _ := st["projects"].([]any)
	if len(ps) != 1 || ps[0].(map[string]any)["name"] != "Mi Tienda de Velas" || ps[0].(map[string]any)["phase"] != "brs" {
		t.Fatalf("the project in the subfolder is listed: %v", st["projects"])
	}
	_, m, _ := run(t, parent, "hook", "session-start")
	if m == nil || !strings.Contains(fmt.Sprint(m), "mi_tienda_de_velas") {
		t.Fatalf("the session hook finds the project in the subfolder: %v", m)
	}
}

func TestRequestDoesNotSendTheUserToTheFile(t *testing.T) { // SwR-089
	dir := sizedProject(t)
	write(t, dir, "requirements/BRS.md", brsDoc)
	attestAll(t, dir, "brs")
	m := must(t, dir, "request", "brs")
	next, _ := m["next"].(string)
	if !strings.Contains(next, "Do not ask the user to open or read any file") || !strings.Contains(next, "summarise") {
		t.Fatalf("the user must get a summary in the chat, not a file to read: %s", next)
	}
}

func TestTemplatesHaveNoApprovalFields(t *testing.T) { // SwR-088
	for _, n := range []string{"BRS", "StRS", "SyRS", "SRS"} {
		b, err := os.ReadFile(filepath.Join(repoRoot(t), "templates", n+".md"))
		if err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"Approval", "Approved by"} {
			if strings.Contains(string(b), bad) {
				t.Errorf("template %s still contains %q: approval lives in the chat", n, bad)
			}
		}
	}
}
