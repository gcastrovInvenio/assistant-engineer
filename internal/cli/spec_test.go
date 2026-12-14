package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
	"time"

	"assistantengineer/internal/state"
)

// project starts a project with a chosen language, ready for interview commands.
func project(t *testing.T) string {
	t.Helper()
	t.Setenv("AE_NO_OPEN", "1")
	dir := t.TempDir()
	must(t, dir, "init")
	must(t, dir, "set", "language", "es")
	return dir
}

// sizedProject is a project whose size is confirmed (medium), so interview
// questions can be queued.
func sizedProject(t *testing.T) string {
	t.Helper()
	dir := project(t)
	must(t, dir, "classify", "--months", "4")
	must(t, dir, "confirm", "size")
	return dir
}

func queueFile(t *testing.T, dir, name, body string) string {
	t.Helper()
	write(t, dir, strings.TrimSuffix(name, ".json")+".txt", compact(body))
	return filepath.Join(dir, strings.TrimSuffix(name, ".json")+".txt")
}

func approvePhase(t *testing.T, dir, phase, doc string) {
	t.Helper()
	write(t, dir, "requirements/"+map[string]string{"brs": "BRS", "strs": "StRS", "syrs": "SyRS", "srs": "SRS"}[phase]+".md", doc)
	if phase == "srs" {
		write(t, dir, "requirements/tests.json", testsJSON)
	}
	attestAll(t, dir, phase)
	must(t, dir, "request", phase)
	must(t, dir, "approve", phase, "--quote", "sí")
}

func allApproved(t *testing.T) string {
	dir := project(t)
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	approvePhase(t, dir, "brs", brsDoc)
	approvePhase(t, dir, "strs", strsDoc)
	approvePhase(t, dir, "syrs", syrsDoc)
	approvePhase(t, dir, "srs", srsDoc)
	return dir
}

func reason(m map[string]any) string { s, _ := m["reason"].(string); return s }

func TestDoctorInstallNeedsApproval(t *testing.T) { // SwR-004, SwR-005
	dir := t.TempDir()
	if code, m, _ := run(t, dir, "doctor", "--install"); code != ExitAuth || reason(m) != "install-not-authorized" {
		t.Fatalf("without --approved nothing is installed and the code is 3: %d %v", code, m)
	}
	_, m, _ := run(t, dir, "doctor")
	first := m["checks"].([]any)[0].(map[string]any)
	if first["id"] != "go" || first["detail"] == "" {
		t.Fatalf("doctor reports Go and its version: %v", first)
	}
}

func TestLanguageComesFirst(t *testing.T) { // SwR-006
	dir := t.TempDir()
	must(t, dir, "init")
	for _, cmd := range [][]string{{"next"}, {"generate", "syrs"}, {"context"}, {"build"}, {"report"}, {"board", "summary"}} {
		if code, m, _ := run(t, dir, cmd...); code != ExitLanguage || reason(m) != "language-not-chosen" {
			t.Errorf("%v before `set language` must exit 4, got %d %v", cmd, code, m)
		}
	}
	must(t, dir, "set", "language", "es")
	if code, _, _ := run(t, dir, "next"); code == ExitLanguage {
		t.Error("with a language the commands work")
	}
}

func TestInitialPhasesAndLockedOpen(t *testing.T) { // SwR-008, SwR-009
	dir := project(t)
	st := must(t, dir, "status")
	ph := st["phases"].(map[string]any)
	if ph["brs"].(map[string]any)["status"] != "open" || ph["strs"].(map[string]any)["status"] != "locked" || ph["srs"].(map[string]any)["status"] != "locked" {
		t.Fatalf("only BRS is open: %v", ph)
	}
	code, m, _ := run(t, dir, "open", "syrs")
	if code != ExitCondition || reason(m) != "phase-locked" {
		t.Fatalf("open on a locked phase: %d %v", code, m)
	}
	if st := must(t, dir, "status"); st["phases"].(map[string]any)["syrs"].(map[string]any)["status"] != "locked" {
		t.Fatal("the phase stays locked")
	}
}

func TestCheckRecordsGateAndListsFailures(t *testing.T) { // SwR-010, SwR-011
	dir := project(t)
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	write(t, dir, "requirements/BRS.md", brsDoc)
	attestAll(t, dir, "brs")
	must(t, dir, "attest", "brs", "problem-and-goal", "fail", "--note", "the problem is unclear")
	_, rep, _ := run(t, dir, "check", "brs")
	if rep["passed"] != false {
		t.Fatalf("a failed attestation fails the gate: %v", rep)
	}
	if s, _ := state.Load(dir); s.Phases["brs"].GatePassed {
		t.Fatal("gatePassed must be false")
	}
	// a requirement without Trace is named with its line and cause
	approvePhase(t, dir, "brs", brsDoc)
	write(t, dir, "requirements/StRS.md", "# StRS\n\n- **StR-01** (Must) The customer needs to pay for a candle without leaving the page.\n")
	attestAll(t, dir, "strs")
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	_, rep, _ = run(t, dir, "check", "strs")
	found := false
	for _, i := range rep["issues"].([]any) {
		im := i.(map[string]any)
		found = found || (im["code"] == "missing-trace" && im["id"] == "StR-01" && im["line"].(float64) == 3)
	}
	if !found {
		t.Fatalf("the failing requirement, its line and the cause must be listed: %v", rep["issues"])
	}
}

func TestApproveNeedsPassedListAndAskedQuestion(t *testing.T) { // SwR-012, SwR-013
	dir := project(t)
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	write(t, dir, "requirements/BRS.md", brsDoc)
	if code, _, _ := run(t, dir, "approve", "brs", "--quote", "sí"); code != ExitCondition {
		t.Fatal("a list that does not pass blocks approval")
	}
	if s, _ := state.Load(dir); s.Phases["brs"].Status != "open" || s.Phases["strs"].Status != "locked" {
		t.Fatal("nothing changes")
	}
	attestAll(t, dir, "brs")
	if m := must(t, dir, "approve", "brs", "--quote", "sí"); m["currentPhase"] != "strs" {
		t.Fatalf("BRS needs a passing list and the user's words: %v", m)
	}
	// SyRS and SRS also need the recorded question "did you review it?"
	dir = project(t)
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	approvePhase(t, dir, "brs", brsDoc)
	approvePhase(t, dir, "strs", strsDoc)
	write(t, dir, "requirements/SyRS.md", syrsDoc)
	attestAll(t, dir, "syrs")
	code, m, _ := run(t, dir, "approve", "syrs", "--quote", "sí")
	if code != ExitCondition || reason(m) != "approval-not-asked" {
		t.Fatalf("approve srs/syrs without the question: %d %v", code, m)
	}
}

func TestClassifyCombinations(t *testing.T) { // SwR-014
	dir := project(t)
	for _, c := range []struct {
		months, signals, want string
	}{{"6", "", "large"}, {"4", "users-over-1000", "medium"}, {"3", "users-over-1000,sensitive-data", "small"}, {"2", "users-over-1000,sensitive-data,manual-labor", "large"}} {
		args := []string{"classify", "--months", c.months}
		if c.signals != "" {
			args = append(args, "--signals", c.signals)
		}
		m := must(t, dir, args...)
		if m["size"] != c.want || len(m["reasons"].([]any)) == 0 {
			t.Errorf("%s months, %q: want %s with reasons, got %v", c.months, c.signals, c.want, m)
		}
	}
}

func TestStRSNeedsConfirmedSize(t *testing.T) { // SwR-015
	dir := project(t)
	must(t, dir, "classify", "--months", "2")
	f := queueFile(t, dir, "q.json", questionsJSON(1, "strs"))
	code, m, _ := run(t, dir, "questions", "add", "--publish", "--file", f)
	if code != ExitCondition || reason(m) != "size-not-confirmed" {
		t.Fatalf("ask in the StRS with an unconfirmed size: %d %v", code, m)
	}
	must(t, dir, "confirm", "size", "--override", "medium")
	if st := must(t, dir, "status"); st["size"] != "medium" {
		t.Fatalf("the confirmed size is stored: %v", st["size"])
	}
}

func TestLimitReachedKeepsDoubtsAsAssumptions(t *testing.T) { // SwR-016, SwR-017
	dir := project(t)
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	approvePhase(t, dir, "brs", brsDoc)
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q7.json", questionsJSON(7, "strs")))
	for i := 1; i <= 7; i++ {
		must(t, dir, "answer", "set", "--id", fmt.Sprintf("strs-q%d", i), "--value", `"a"`)
	}
	// an eighth question and two doubts: refused, and the doubts become assumptions
	var qs []string
	for i := 8; i <= 10; i++ {
		qs = append(qs, fmt.Sprintf(`{"id":"strs-q%d","text":"Q%d?","crucial":"x","type":"short","proposal":"keep it simple"}`, i, i))
	}
	code, m, _ := run(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q8.json", `{"phase":"strs","questions":[`+strings.Join(qs, ",")+`]}`))
	if code != ExitCondition || reason(m) != "limit-reached" {
		t.Fatalf("beyond the limit: %d %v", code, m)
	}
	st := must(t, dir, "status")
	if n := len(st["assumptions"].([]any)); n != 3 {
		t.Fatalf("the pending doubts appear as visible assumptions, got %d: %v", n, st["assumptions"])
	}
	if st["phases"].(map[string]any)["strs"].(map[string]any)["status"] != "open" {
		t.Fatal("the phase is not blocked")
	}
	if code, m, _ := run(t, dir, "answer", "set", "--id", "late", "--value", `"x"`); code != ExitCondition || reason(m) != "limit-reached" {
		t.Fatalf("a new question after the limit is refused: %d %v", code, m)
	}
}

func TestShortAnswerAtMost200Characters(t *testing.T) { // SwR-018
	dir := sizedProject(t)
	if code, m, _ := run(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "bad.json", `{"phase":"brs","questions":[{"id":"e","text":"Essay","crucial":"x","type":"essay"}]}`)); code != ExitCondition || reason(m) != "invalid-question-type" {
		t.Fatalf("any other type is refused: %d %v", code, m)
	}
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", `{"phase":"brs","questions":[{"id":"s","text":"Say it","crucial":"x","type":"short"}]}`))
	if code, m, _ := run(t, dir, "answer", "set", "--id", "s", "--value", `"`+strings.Repeat("x", 201)+`"`); code != ExitCondition || reason(m) != "answer-too-long" {
		t.Fatalf("201 characters: %d %v", code, m)
	}
	if st := must(t, dir, "status"); st["answered"].(float64) != 0 {
		t.Fatal("the long answer is not saved")
	}
	must(t, dir, "answer", "set", "--id", "s", "--value", `"`+strings.Repeat("x", 200)+`"`)
}

func TestProposalWithoutCrucialMarkBecomesAssumption(t *testing.T) { // SwR-020
	dir := sizedProject(t)
	code, _, _ := run(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", `{"phase":"brs","questions":[{"id":"p","text":"Use a blue logo?","type":"short","proposal":"blue"}]}`))
	if code != 0 {
		t.Fatalf("code %d", code)
	}
	st := must(t, dir, "status")
	if len(st["assumptions"].([]any)) != 1 || st["currentQuestion"] != nil {
		t.Fatalf("saved as an assumption and not shown as a question: %v", st)
	}
}

func TestDelegatedAnswersAndCorrections(t *testing.T) { // SwR-021, SwR-022
	dir := sizedProject(t)
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", questionsJSON(2, "brs")))
	must(t, dir, "answer", "delegate", "--id", "brs-q1")
	must(t, dir, "answer", "set", "--id", "brs-q1", "--value", `"a"`, "--delegated")
	st := must(t, dir, "status")
	if a := st["assumptions"].([]any)[0].(map[string]any); a["source"] != "delegated" || a["value"] != "a" {
		t.Fatalf("a delegated answer is visible with its origin: %v", a)
	}
	must(t, dir, "answer", "set", "--id", "brs-q1", "--value", `"b"`)
	s, _ := state.Load(dir)
	if _, a := s.FindAnswer("brs-q1"); a.Source != "user" || a.Value != "b" {
		t.Fatalf("the user's correction replaces it and becomes `user`: %+v", a)
	}
}

func TestProgressInAMediumProject(t *testing.T) { // SwR-024
	dir := project(t)
	must(t, dir, "classify", "--months", "4")
	must(t, dir, "confirm", "size")
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", questionsJSON(6, "brs")))
	for i := 1; i <= 4; i++ {
		must(t, dir, "answer", "set", "--id", fmt.Sprintf("brs-q%d", i), "--value", `"a"`)
	}
	if st := must(t, dir, "status"); st["answered"].(float64) != 4 || st["remaining"].(float64) != 6 {
		t.Fatalf("4 answered and 6 remaining: %v %v", st["answered"], st["remaining"])
	}
}

func TestResumeAtTheCurrentQuestion(t *testing.T) { // SwR-026
	dir := sizedProject(t)
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", questionsJSON(5, "brs")))
	for i := 1; i <= 3; i++ {
		must(t, dir, "answer", "set", "--id", fmt.Sprintf("brs-q%d", i), "--value", `"a"`)
	}
	st := must(t, dir, "status")
	if q := st["currentQuestion"].(map[string]any); q["id"] != "brs-q4" {
		t.Fatalf("the current question is the fourth: %v", q)
	}
	s, _ := state.Load(dir)
	if len(s.Answers) != 3 {
		t.Fatal("the first three answers stay")
	}
}

func TestStateSchemaHasTheDocumentedFields(t *testing.T) { // SwR-027
	dir := project(t)
	b, _ := os.ReadFile(state.Path(dir))
	var m map[string]any
	json.Unmarshal(b, &m)
	for _, k := range []string{"schemaVersion", "language", "mode", "phases", "answers", "decisions", "references", "personalData"} {
		if _, ok := m[k]; !ok {
			t.Errorf("state.json lacks %q", k)
		}
	}
	if m["schemaVersion"].(float64) != 2 {
		t.Error("schemaVersion is 2")
	}
	if _, has := m["size"]; has {
		t.Error("size is empty until confirmed")
	}
	for _, p := range state.DocPhases {
		ph := m["phases"].(map[string]any)[p].(map[string]any)
		if _, ok := ph["status"]; !ok {
			t.Errorf("phase %s lacks a status", p)
		}
	}
}

func TestDamagedStateIsRestoredFromBackup(t *testing.T) { // SwR-028
	dir := project(t)
	must(t, dir, "set", "project", "Velas")
	must(t, dir, "set", "idea", "Vender velas")
	b, _ := os.ReadFile(state.Path(dir))
	os.WriteFile(state.Path(dir), b[:len(b)/2], 0o644) // truncated
	st := must(t, dir, "status")
	w, _ := json.Marshal(st["warnings"])
	if !strings.Contains(string(w), "state-restored") || st["project"] != "Velas" {
		t.Fatalf("the backup is restored with a notice: %s", w)
	}
	if st2 := must(t, dir, "status"); st2["warnings"] != nil {
		t.Fatal("the next read is clean")
	}
}

func TestGenerateNeedsTheApprovedPreviousPhase(t *testing.T) { // SwR-029
	dir := project(t)
	if code, m, _ := run(t, dir, "generate", "syrs"); code != ExitCondition || reason(m) != "phase-locked" {
		t.Fatalf("generate before the StRS is approved: %d %v", code, m)
	}
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	approvePhase(t, dir, "brs", brsDoc)
	approvePhase(t, dir, "strs", strsDoc)
	m := must(t, dir, "generate", "syrs")
	up, _ := json.Marshal(m["upstream"])
	if !strings.Contains(string(up), "StR-01") || len(m["questions"].([]any)) != 0 || m["template"] == "" {
		t.Fatalf("the template, the StRS requirements and no questions: %v", m)
	}
}

func TestDecisionNeedsAnOutcomeForEachOption(t *testing.T) { // SwR-030
	dir := project(t)
	code, m, _ := run(t, dir, "decision", "add", "--description", "Where orders are kept", "--options", `[{"name":"database","outcome":""},{"name":"file","outcome":"Simple, but one person at a time"}]`, "--chosen", "file", "--reason", "one shop")
	if code != ExitCondition || reason(m) != "missing-outcome" {
		t.Fatalf("an option without a result: %d %v", code, m)
	}
	must(t, dir, "decision", "add", "--description", "Where orders are kept", "--options", `[{"name":"shared list","outcome":"Everyone sees the same orders at once"},{"name":"file","outcome":"Simple, but one person at a time"}]`, "--chosen", "file", "--reason", "one shop")
	if s, _ := state.Load(dir); len(s.Decisions) != 1 || s.Decisions[0].Reason != "one shop" {
		t.Fatalf("%+v", s.Decisions)
	}
}

func TestReferenceNeedsPermission(t *testing.T) { // SwR-034
	dir := project(t)
	must(t, dir, "reference", "add", "--name", "Etsy")
	if code, m, _ := run(t, dir, "reference", "note", "--name", "Etsy", "--text", "has shops"); code != ExitCondition || reason(m) != "permission-required" {
		t.Fatalf("a note without permission: %d %v", code, m)
	}
	must(t, dir, "reference", "grant", "--name", "Etsy")
	must(t, dir, "reference", "note", "--name", "Etsy", "--text", "has shops")
	must(t, dir, "reference", "add", "--name", "Shopify")
	must(t, dir, "reference", "deny", "--name", "Shopify")
	s, _ := state.Load(dir)
	if s.References[0].Status != "granted" || s.References[1].Status != "denied" || len(s.References[1].Notes) != 0 {
		t.Fatalf("%+v", s.References)
	}
}

func TestPersonalDataIsFlaggedAndWarned(t *testing.T) { // SwR-036
	dir := sizedProject(t)
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", `{"phase":"brs","questions":[{"id":"pd","text":"Do you keep customer data?","crucial":"x","type":"short"}]}`))
	must(t, dir, "answer", "set", "--id", "pd", "--value", `"sí, guardo correos de clientes"`)
	st := must(t, dir, "status")
	w, _ := json.Marshal(st["warnings"])
	if st["personalData"] != true || !strings.Contains(string(w), "personal-data") || !strings.Contains(string(w), "data-protection") {
		t.Fatalf("personalData and the warning: %v %s", st["personalData"], w)
	}
	if strings.Contains(strings.ToLower(string(w)), "article") || strings.Contains(strings.ToLower(string(w)), "gdpr") {
		t.Fatal("the plugin does not carry law text")
	}
}

func TestPrivacyPointsCannotBeSkippedWithPersonalData(t *testing.T) { // SwR-037
	dir := project(t)
	must(t, dir, "classify", "--months", "2", "--signals", "sensitive-data")
	must(t, dir, "confirm", "size")
	approvePhase(t, dir, "brs", brsDoc)
	approvePhase(t, dir, "strs", strsDoc)
	write(t, dir, "requirements/SyRS.md", syrsDoc)
	attestAll(t, dir, "syrs")
	must(t, dir, "attest", "syrs", "arch-privacy", "skipped", "--note", "not needed")
	_, rep, _ := run(t, dir, "check", "syrs")
	found := false
	for _, i := range rep["issues"].([]any) {
		found = found || i.(map[string]any)["code"] == "privacy-required"
	}
	if rep["passed"] != false || !found {
		t.Fatalf("a skipped privacy point with personal data fails with privacy-required: %v", rep)
	}
}

func TestContextAndBuildNeedFourApprovals(t *testing.T) { // SwR-038
	dir := project(t)
	for _, c := range []string{"context", "build"} {
		if code, m, _ := run(t, dir, c); code != ExitCondition || reason(m) != "documents-not-approved" {
			t.Fatalf("%s without approvals: %d %v", c, code, m)
		}
	}
	dir = allApproved(t)
	must(t, dir, "decision", "add", "--description", "d", "--options", `[{"name":"a","outcome":"x happens"},{"name":"b","outcome":"y happens"}]`, "--chosen", "a", "--reason", "r")
	m := must(t, dir, "context")
	for _, k := range []string{"requirements", "decisions", "assumptions", "priorities"} {
		if m[k] == nil {
			t.Errorf("context lacks %s", k)
		}
	}
	must(t, dir, "build")
}

func TestEverySoftwareRequirementNeedsATest(t *testing.T) { // SwR-040
	dir := project(t)
	must(t, dir, "classify", "--months", "2")
	must(t, dir, "confirm", "size")
	approvePhase(t, dir, "brs", brsDoc)
	approvePhase(t, dir, "strs", strsDoc)
	approvePhase(t, dir, "syrs", syrsDoc)
	write(t, dir, "requirements/SRS.md", srsDoc)
	attestAll(t, dir, "srs")
	_, rep, _ := run(t, dir, "check", "srs")
	if rep["passed"] != false || !strings.Contains(fmt.Sprint(rep["items"]), "SwR-01") {
		t.Fatalf("a requirement with no test fails and is named: %v", rep["items"])
	}
	write(t, dir, "requirements/tests.json", testsJSON)
	if _, rep, _ := run(t, dir, "check", "srs"); rep["passed"] != true {
		t.Fatalf("with a test it passes: %v", rep)
	}
}

func TestDoneNamesTheUnmetRequirements(t *testing.T) { // SwR-042
	dir := allApproved(t)
	must(t, dir, "board", "record", "--test", "T1", "--result", "fail", "--plain", "The card is charged twice.")
	code, m, _ := run(t, dir, "done")
	if code != ExitCondition || reason(m) != "product-not-finished" || m["unmet"] == nil {
		t.Fatalf("done with a failing test: %d %v", code, m)
	}
	if s, _ := state.Load(dir); s.Finished {
		t.Fatal("the product is not marked finished")
	}
}

func TestFailedResultNeedsAPlainExplanation(t *testing.T) { // SwR-043
	dir := allApproved(t)
	if code, m, _ := run(t, dir, "board", "record", "--test", "T1", "--result", "fail"); code != ExitCondition || reason(m) != "missing-plain-explanation" {
		t.Fatalf("%d %v", code, m)
	}
}

func TestBoardSummaryHasOneLinePerNeed(t *testing.T) { // SwR-045
	dir := allApproved(t)
	m := must(t, dir, "board", "summary")
	lines := m["lines"].([]any)
	if len(lines) != 1 || lines[0].(map[string]any)["status"] != "pending" {
		t.Fatalf("%v", lines)
	}
}

func TestExportDefaultsToDocxAndAsksForTheFormat(t *testing.T) { // SwR-046
	dir := project(t)
	write(t, dir, "requirements/SRS.md", srsDoc)
	m := must(t, dir, "export")
	if m["askFormat"] == nil {
		t.Fatalf("the agent is told to ask for the format: %v", m)
	}
	if _, err := os.Stat(filepath.Join(dir, "requirements/export/SRS.docx")); err != nil {
		t.Fatal("DOCX is the default")
	}
	if m := must(t, dir, "export", "--format", "odt"); m["askFormat"] != nil {
		t.Fatal("a chosen format needs no question")
	}
	if code, _, _ := run(t, dir, "export", "--format", "pdf"); code != ExitUsage {
		t.Fatal("only docx, odt and md")
	}
}

func TestFourDiagramTypes(t *testing.T) { // SwR-047
	dir := allApproved(t)
	write(t, dir, "arch.txt", "web: Page | the user's browser\ncore: Helper | rules and state\nfiles: Folder | the project\nweb -> core: asks\ncore -> files: saves\n")
	for _, typ := range []string{"phases", "trace", "architecture", "tests"} {
		args := []string{"diagram", "--type", typ, "--out", "requirements/diagrams/" + typ}
		if typ == "architecture" {
			args = append(args, "--file", "arch.txt")
		}
		must(t, dir, args...)
		for _, ext := range []string{".svg", ".png"} {
			if fi, err := os.Stat(filepath.Join(dir, "requirements/diagrams/"+typ+ext)); err != nil || fi.Size() == 0 {
				t.Errorf("%s%s was not written", typ, ext)
			}
		}
	}
}

func TestExportKeepsDiagramsWhateverTheChannel(t *testing.T) { // SwR-049
	dir := project(t)
	write(t, dir, "requirements/SRS.md", srsDoc+"\n```diagram\na: Customer | pays\nb: Shop\na -> b: order\n```\n")
	must(t, dir, "export", "srs", "--format", "odt")
	b, _ := os.ReadFile(filepath.Join(dir, "requirements/export/SRS.odt"))
	if !strings.Contains(string(b), "Pictures/") {
		t.Fatal("the ODT contains the diagram image")
	}
}

func TestExportFallbackWarnsAndLeavesTheStateAlone(t *testing.T) { // SwR-050
	dir := project(t)
	write(t, dir, "requirements/SRS.md", srsDoc)
	os.MkdirAll(filepath.Join(dir, "requirements/export/SRS.docx"), 0o755) // makes DOCX impossible
	before, _ := os.ReadFile(state.Path(dir))
	code, m, _ := run(t, dir, "export", "srs", "--format", "docx")
	if code != 0 || m["warning"] != "export-fallback" {
		t.Fatalf("export-fallback with exit 0: %d %v", code, m)
	}
	if _, err := os.Stat(filepath.Join(dir, "requirements/export/SRS.md")); err != nil {
		t.Fatal("Markdown was delivered")
	}
	if after, _ := os.ReadFile(state.Path(dir)); string(after) != string(before) {
		t.Fatal("the state is untouched")
	}
}

func TestPathsOutsideTheProjectAreRefused(t *testing.T) { // SwR-055
	dir := project(t)
	outside := filepath.Join(filepath.Dir(dir), "outside-"+filepath.Base(dir))
	os.MkdirAll(outside, 0o755)
	defer os.RemoveAll(outside)
	write(t, dir, "d.txt", "a: A | x\nb: B\na -> b: y\n")
	write(t, dir, "requirements/SRS.md", srsDoc)
	for name, args := range map[string][]string{
		"relative":    {"diagram", "--file", "d.txt", "--out", "../fuera"},
		"absolute":    {"diagram", "--file", "d.txt", "--out", filepath.Join(outside, "x")},
		"export":      {"export", "srs", "--out", "../fuera"},
		"read":        {"questions", "add", "--publish", "--file", filepath.Join(outside, "q.json")},
		"dotdot read": {"questions", "add", "--publish", "--file", "../fuera.json"},
	} {
		if code, m, _ := run(t, dir, args...); code != ExitCondition || reason(m) != "path-outside-project" {
			t.Errorf("%s: %d %v", name, code, m)
		}
	}
	// a link that points outside is refused too
	if err := os.Symlink(outside, filepath.Join(dir, "link")); err == nil {
		if code, m, _ := run(t, dir, "diagram", "--file", "d.txt", "--out", "link/x"); code != ExitCondition || reason(m) != "path-outside-project" {
			t.Errorf("symbolic link: %d %v", code, m)
		}
	}
	if _, err := os.Stat(filepath.Join(outside, "x.svg")); err == nil {
		t.Fatal("nothing was written outside")
	}
	must(t, dir, "diagram", "--file", "d.txt", "--out", "requirements/diagrams/ok")
}

func TestTransparencyCreatesNothing(t *testing.T) { // SwR-056
	dir := t.TempDir()
	m := must(t, dir, "transparency")
	b, _ := json.Marshal(m["writes"])
	if !strings.Contains(string(b), ".assistantengineer/state.json") || !strings.Contains(string(b), "requirements/") {
		t.Fatalf("it lists the files: %s", b)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Fatal("it must not create any file")
	}
}

func TestInternalErrorsAndPanicsExitWithSix(t *testing.T) { // SwR-061
	dir := project(t)
	commands["boom"] = func(a *App, args []string) (any, int, error) { panic("secret detail " + a.Project) }
	defer delete(commands, "boom")
	before, _ := os.ReadFile(state.Path(dir))
	code, m, raw := run(t, dir, "boom")
	if code != ExitInternal || m["alternative"] == nil || strings.Contains(raw, dir) || strings.Contains(raw, "secret detail") {
		t.Fatalf("a panic exits with 6, offers an alternative and shows no detail of the computer: %d %s", code, raw)
	}
	// an error whose text holds a path is scrubbed
	commands["leak"] = func(a *App, args []string) (any, int, error) {
		return nil, 0, fmt.Errorf("cannot open %s/x", a.Project)
	}
	defer delete(commands, "leak")
	if code, _, raw := run(t, dir, "leak"); code != ExitInternal || strings.Contains(raw, dir) {
		t.Fatalf("paths are scrubbed: %d %s", code, raw)
	}
	// an export that cannot be written in any format
	write(t, dir, "requirements/SRS.md", srsDoc)
	os.MkdirAll(filepath.Join(dir, "requirements/export/SRS.docx"), 0o755)
	os.MkdirAll(filepath.Join(dir, "requirements/export/SRS.md"), 0o755)
	if code, m, _ := run(t, dir, "export", "srs", "--format", "docx"); code != ExitInternal || m["alternative"] == nil {
		t.Fatalf("a forced error during export: %d %v", code, m)
	}
	if after, _ := os.ReadFile(state.Path(dir)); string(after) != string(before) {
		t.Fatal("the state did not change")
	}
}

func TestStatePerformance(t *testing.T) { // SwR-063
	dir := sizedProject(t)
	must(t, dir, "questions", "add", "--publish", "--file", queueFile(t, dir, "q.json", questionsJSON(1, "brs")))
	const n = 1000
	var ds []time.Duration
	for i := 0; i < n; i++ {
		start := time.Now()
		_, err := state.Update(dir, func(s *state.State) error {
			s.SetAnswer(state.Answer{ID: "brs-q1", Phase: "brs", Type: "single", Value: "a", Source: "user"})
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		s, _ := state.Load(dir)
		_ = s.Remaining("brs") + s.Asked("brs")
		ds = append(ds, time.Since(start))
	}
	sort.Slice(ds, func(i, j int) bool { return ds[i] < ds[j] })
	if p95 := ds[n*95/100]; p95 > 200*time.Millisecond {
		t.Errorf("p95 of save + read + progress is %v, the limit is 200 ms", p95)
	}
}

func TestLargeDocumentsAreFast(t *testing.T) { // SwR-065
	dir := project(t)
	var b strings.Builder
	b.WriteString("# BRS\n\n")
	for i := 1; i <= 200; i++ {
		fmt.Fprintf(&b, "- **BR-%03d** (Must) The business needs thing number %d to reach customers.\n", i, i)
	}
	write(t, dir, "requirements/BRS.md", b.String())
	start := time.Now()
	run(t, dir, "check", "brs")
	if d := time.Since(start); d > time.Second {
		t.Errorf("checking 200 requirements took %v, the limit is 1 s", d)
	}
	var doc strings.Builder
	doc.WriteString("# SRS\n\n")
	for i := 0; i < 100*45; i++ { // about 100 pages of text
		fmt.Fprintf(&doc, "Paragraph %d of the long document keeps the export busy with a sentence of reasonable length.\n\n", i)
	}
	write(t, dir, "requirements/SRS.md", doc.String())
	start = time.Now()
	must(t, dir, "export", "srs", "--format", "docx")
	if d := time.Since(start); d > 10*time.Second {
		t.Errorf("exporting 100 pages took %v, the limit is 10 s", d)
	}
}

var terminalOrder = regexp.MustCompile("(?i)(run|execute|type|enter|launch|ejecuta|escribe|corre) (the )?(this |the following )?(command|`|in (a|your|the) (terminal|console))")

// SwR-066: messages meant for the user never ask them to use a terminal.
func TestUserMessagesNeverAskForTerminalCommands(t *testing.T) {
	dir := t.TempDir()
	var texts []string
	for _, cmd := range [][]string{{"transparency"}, {"doctor"}, {"doctor", "--install"}} {
		_, _, raw := run(t, dir, cmd...)
		texts = append(texts, raw)
	}
	for _, f := range []string{"../doctor/doctor.go"} {
		b, _ := os.ReadFile(f)
		texts = append(texts, string(b))
	}
	for _, tx := range texts {
		if m := terminalOrder.FindString(tx); m != "" && !strings.Contains(tx, "agent") {
			t.Errorf("a message tells the user to run something: %q", m)
		}
	}
	if _, _, raw := run(t, dir, "transparency"); strings.Contains(raw, "run `verify`") {
		t.Error("the user is not told to run verify themselves")
	}
}

func passingProject(t *testing.T) string {
	dir := allApproved(t)
	must(t, dir, "board", "record", "--test", "T1", "--result", "pass")
	return dir
}

func TestDoneNeedsALinterOrARecordedRefusal(t *testing.T) { // SwR-078
	dir := passingProject(t)
	if code, m, _ := run(t, dir, "done"); code != ExitCondition || reason(m) != "lint-not-configured" {
		t.Fatalf("%d %v", code, m)
	}
	write(t, dir, ".golangci.yml", "version: \"2\"\n")
	must(t, dir, "done")
}

func TestCITemplateHasCacheSlotConcurrencyAndLint(t *testing.T) { // SwR-079
	_, _, txt := run(t, t.TempDir(), "template", "ci")
	for _, want := range []string{"concurrency:", "cancel-in-progress: true", "lint:", "LINT_COMMAND", "only the new changes"} {
		if !strings.Contains(txt, want) {
			t.Errorf("the CI template lacks %q", want)
		}
	}
}

func TestReadmeIsWrittenFromTheApprovedDocuments(t *testing.T) { // SwR-080
	dir := passingProject(t)
	must(t, dir, "set", "project", "neurodivergent-ultimate_agent")
	m := must(t, dir, "readme")
	if m["written"] != "README.md" || m["pending"] == nil {
		t.Fatalf("a README with placeholders says so: %v", m)
	}
	b, _ := os.ReadFile(filepath.Join(dir, "README.md"))
	s := string(b)
	if !strings.HasPrefix(s, `<h1 align="center">Neurodivergent Ultimate Agent</h1>`) {
		t.Fatalf("the title is centred and written in words: %.80s", s)
	}
	if !strings.Contains(s, "- charge") || strings.Contains(s, "SwR-") {
		t.Errorf("it lists what passes and invents nothing: %s", s)
	}
	for _, l := range regexp.MustCompile(`\]\(([^)]+)\)`).FindAllStringSubmatch(s, -1) {
		if _, err := os.Stat(filepath.Join(dir, l[1])); err != nil {
			t.Errorf("a link points to a file that does not exist: %s", l[1])
		}
	}
	// an existing README is never replaced without asking
	if code, m, _ := run(t, dir, "readme"); code != ExitCondition || reason(m) != "readme-exists" {
		t.Fatalf("%d %v", code, m)
	}
	must(t, dir, "readme", "--overwrite", "--run", "Open index.html.", "--license", "MIT")
	if b, _ := os.ReadFile(filepath.Join(dir, "README.md")); !strings.Contains(string(b), "MIT") {
		t.Fatal("the licence the user chose is written")
	}
}

func TestReadmeNeedsApprovedDocuments(t *testing.T) { // SwR-080
	dir := project(t)
	if code, m, _ := run(t, dir, "readme"); code != ExitCondition || reason(m) != "documents-not-approved" {
		t.Fatalf("%d %v", code, m)
	}
}
