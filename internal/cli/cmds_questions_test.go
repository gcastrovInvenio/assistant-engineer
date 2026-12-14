package cli

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

func runIn(t *testing.T, dir, stdin string, args ...string) (int, map[string]any, string) {
	t.Helper()
	return runStdin(t, dir, stdin, args...)
}

const twoQuestions = `# phase: brs
? brs-users single | Who will use it?
- alone | Only me
- team | My team
crucial: decides who logs in

? brs-name short | What is it called?
crucial: names the product
`

// SwR-094, SwR-095: add, list, show, update, archive.
func TestQuestionsAddListShowUpdateArchive(t *testing.T) {
	dir := sizedProject(t)
	code, m, raw := runIn(t, dir, twoQuestions, "questions", "add")
	if code != 0 || m["round"] != float64(1) || m["queued"] != float64(2) {
		t.Fatalf("add: %d %s", code, raw)
	}
	_, l, _ := runIn(t, dir, "", "questions", "list")
	lines := fmt.Sprint(l["questions"])
	if !strings.Contains(lines, "brs-users single draft round=1") {
		t.Fatalf("list shows id, type, status and round without the texts: %s", lines)
	}
	_, sh, _ := runIn(t, dir, "", "questions", "show", "brs-users")
	if sh["status"] != "draft" || sh["question"].(map[string]any)["text"] != "Who will use it?" {
		t.Fatalf("show: %v", sh)
	}
	upd := "? brs-users single | Who will use the product?\n- alone | Only me\n- team | My team\ncrucial: decides who logs in\n"
	if code, _, raw := runIn(t, dir, upd, "questions", "update", "brs-users"); code != 0 {
		t.Fatalf("a draft can be updated: %s", raw)
	}
	_, sh, _ = runIn(t, dir, "", "questions", "show", "brs-users")
	if sh["question"].(map[string]any)["text"] != "Who will use the product?" {
		t.Fatalf("update changed the text: %v", sh)
	}
	if code, m, _ := runIn(t, dir, "? other short | x\n", "questions", "update", "brs-users"); code != ExitCondition || m["fix"] == nil {
		t.Fatalf("update needs the same id: %v", m)
	}
	must(t, dir, "questions", "publish")
	if code, m, _ := runIn(t, dir, upd, "questions", "update", "brs-users"); code != ExitCondition || reason(m) != "question-published" {
		t.Fatalf("a published question cannot be changed: %d %v", code, m)
	}
	must(t, dir, "questions", "archive", "brs-name")
	_, l, _ = runIn(t, dir, "", "questions", "list", "--status", "archived")
	if !strings.Contains(fmt.Sprint(l["questions"]), "brs-name") {
		t.Fatalf("archive keeps the question, marked archived: %v", l)
	}
	if code, _, _ := runIn(t, dir, "", "questions", "show", "nope"); code != ExitCondition {
		t.Fatal("an unknown id is refused")
	}
	// archived is not deleted: the question can still be shown
	if _, sh, _ := runIn(t, dir, "", "questions", "show", "brs-name"); sh["status"] != "archived" {
		t.Fatalf("archived question still exists: %v", sh)
	}
}

// SwR-094: a wrong round saves nothing and counts the attempt; after three the agent goes to the chat.
func TestQuestionsAddRefusesAndCountsAttempts(t *testing.T) {
	dir := sizedProject(t)
	bad := "? brs-x essay | Text\n"
	for i := 1; i <= 3; i++ {
		code, m, _ := runIn(t, dir, bad, "questions", "add")
		if code != ExitCondition || m["problems"] == nil || m["attempt"] != float64(i) {
			t.Fatalf("attempt %d: %d %v", i, code, m)
		}
		if i == 3 && !strings.Contains(fmt.Sprint(m["fix"]), "questions done --chat") {
			t.Fatalf("after three failures the fix moves the round to the chat: %v", m["fix"])
		}
	}
	if st, _ := questions.Load(dir); len(st.Rounds) != 0 {
		t.Fatal("a refused round must save nothing")
	}
	if code, _, _ := runIn(t, dir, "? a short | A\n? a short | B\n", "questions", "add"); code != ExitCondition {
		t.Fatal("repeated ids are refused")
	}
	must2(t, dir, twoQuestions, "questions", "add")
	if st, _ := questions.Load(dir); st.Failures != 0 {
		t.Fatalf("a good round resets the counter: %d", st.Failures)
	}
	if _, m, _ := runIn(t, dir, "", "questions", "done", "--chat"); m["ok"] != true {
		t.Fatal("done --chat")
	}
	if st, _ := questions.Load(dir); !st.UseChat {
		t.Fatal("the store remembers the rest goes to the chat")
	}
}

func must2(t *testing.T, dir, stdin string, args ...string) map[string]any {
	t.Helper()
	code, m, raw := runIn(t, dir, stdin, args...)
	if code != 0 {
		t.Fatalf("%v failed (%d): %s", args, code, raw)
	}
	return m
}

// markAnswered plays the part of the page: the user sent the round.
func markAnswered(t *testing.T, dir string, n int) {
	t.Helper()
	if _, err := questions.Mutate(dir, func(st *questions.Store, _ *state.State) error {
		r := st.Round(n)
		r.Status, r.EndedAt = questions.Answered, "2026-12-14T10:00:00Z"
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// SwR-106, SwR-107: publish, read the answers once, and a read round does not wake the agent again.
func TestPublishAnswersAndRead(t *testing.T) {
	dir := sizedProject(t)
	must2(t, dir, twoQuestions, "questions", "add")
	if code, m, _ := runIn(t, dir, "", "answers", "--round", "1"); code != ExitCondition || reason(m) != "round-not-answered" {
		t.Fatalf("a round that was not sent has no answers: %v", m)
	}
	pub := must(t, dir, "questions", "publish")
	if pub["published"] != float64(2) || pub["ui"] != "unavailable" {
		t.Fatalf("publish without a page says so: %v", pub)
	}
	must(t, dir, "answer", "set", "--id", "brs-users", "--value", `"team"`)
	must(t, dir, "answer", "set", "--id", "brs-name", "--value", `"Luna"`)
	markAnswered(t, dir, 1)
	a := must(t, dir, "answers", "--round", "1")
	if a["answers"] != "brs-users = team\nbrs-name = \"Luna\"" {
		t.Fatalf("answers in the compact format: %q", a["answers"])
	}
	if st, _ := questions.Load(dir); st.Round(1).Status != questions.Read || st.Round(1).ReadAt == "" {
		t.Fatal("reading marks the round as read")
	}
	if a2 := must(t, dir, "answers", "--round", "1"); a2["answers"] != a["answers"] {
		t.Fatal("reading again gives the same text")
	}
}

// SwR-107: a shown round cannot be replaced; an answered one must be read first.
func TestPublishOneRoundAtATime(t *testing.T) {
	dir := sizedProject(t)
	must2(t, dir, twoQuestions, "questions", "add")
	must(t, dir, "questions", "publish")
	next := "? brs-more short | More?\ncrucial: x\n"
	must2(t, dir, next, "questions", "add")
	// a round asked in the chat is replaced by the next one
	must(t, dir, "questions", "publish")
	if st, _ := questions.Load(dir); st.Round(1).Status != questions.Archived {
		t.Fatalf("an unseen round is replaced: %s", st.Round(1).Status)
	}
	// a round shown on the page stays until it is sent and read
	questions.Mutate(dir, func(st *questions.Store, _ *state.State) error { st.Round(2).Shown = true; return nil })
	must2(t, dir, "? brs-third short | Third?\ncrucial: x\n", "questions", "add")
	if code, m, _ := runIn(t, dir, "", "questions", "publish"); code != ExitCondition || reason(m) != "round-open" {
		t.Fatalf("a round the user is answering is not replaced: %v", m)
	}
	markAnswered(t, dir, 2)
	if code, m, _ := runIn(t, dir, "", "questions", "publish"); code != ExitCondition || reason(m) != "round-unread" {
		t.Fatalf("an answered round must be read first: %v", m)
	}
	must(t, dir, "answers", "--round", "2")
	must(t, dir, "questions", "publish")
}

// SwR-097: follow-up rounds are free and their answers do not count.
func TestFollowupRoundsDoNotCountAgainstTheLimit(t *testing.T) {
	dir := sizedProject(t)
	must2(t, dir, compact(questionsJSON(10, "brs")), "questions", "add", "--publish")
	for i := 1; i <= 10; i++ {
		must(t, dir, "answer", "set", "--id", fmt.Sprintf("brs-q%d", i), "--value", `"a"`)
	}
	s, _ := state.Load(dir)
	if s.Remaining("brs") != 0 {
		t.Fatalf("the limit of the phase is reached: %d", s.Remaining("brs"))
	}
	if code, m, _ := runIn(t, dir, "? brs-late single | Late?\n- a | A\n- b | B\ncrucial: x\n", "questions", "add"); code != ExitCondition || reason(m) != "limit-reached" {
		t.Fatalf("a normal round over the limit becomes assumptions: %v", m)
	}
	follow := "? brs-clarify short | Could you say more about the first answer?\n"
	if code, _, raw := runIn(t, dir, follow, "questions", "add", "--followup", "--publish"); code != 0 {
		t.Fatalf("a follow-up round is allowed over the limit: %s", raw)
	}
	must(t, dir, "answer", "set", "--id", "brs-clarify", "--value", `"more"`)
	s, _ = state.Load(dir)
	if _, a := s.FindAnswer("brs-clarify"); a == nil || !a.Followup {
		t.Fatal("the answer is marked as a follow-up")
	}
	if s.Asked("brs") != 10 {
		t.Fatalf("a follow-up answer does not count: %d", s.Asked("brs"))
	}
}

// SwR-097: queue is gone; the old JSON batch is not accepted any more.
func TestQueueCommandIsRetired(t *testing.T) {
	dir := sizedProject(t)
	if code, _, _ := run(t, dir, "queue", "--file", "x.json"); code != ExitUsage {
		t.Fatalf("`queue` no longer exists: %d", code)
	}
	if code, _, _ := runIn(t, dir, `{"phase":"brs","questions":[{"id":"a","text":"A","type":"short"}]}`, "questions", "add"); code != ExitCondition {
		t.Fatal("a JSON batch is not the compact format")
	}
}

// SwR-096: the repair command rebuilds a damaged store and tells the agent.
func TestQuestionsRepairCommand(t *testing.T) {
	dir := sizedProject(t)
	must2(t, dir, twoQuestions, "questions", "add")
	must2(t, dir, "? brs-x short | X?\ncrucial: y\n", "questions", "add")
	os.WriteFile(questions.Path(dir), []byte("{broken"), 0o644)
	m := must(t, dir, "questions", "repair")
	rep, _ := m["repaired"].(map[string]any)
	if rep["from"] != "backup" {
		t.Fatalf("repaired from the backup: %v", m)
	}
	if _, l, _ := runIn(t, dir, "", "questions", "list"); l["repaired"] != nil || len(l["questions"].([]any)) == 0 {
		t.Fatalf("after repair the list is clean: %v", l)
	}
}
