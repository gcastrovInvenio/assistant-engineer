package questions

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"assistantengineer/internal/state"
)

const sample = `# phase: brs
# title: Why this project exists

? brs-users single | Who will have the problem this solves?
- alone | Only me
- team | My team
- clients | My clients
why: It decides who everything else is designed for.
crucial: decides who logs in

? brs-priority scale 1-5 | How urgent is it? | It can wait | It is urgent
crucial: decides the schedule

? brs-budget points 10 | Spread 10 points over what matters most
- price | Low price
- speed | Speed
crucial: decides the trade-offs

? brs-name short | What is your business called?
crucial: names the product

! brs-assume-1 | Visitors can browse the catalogue without an account.
`

func project(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if _, err := state.Init(dir); err != nil {
		t.Fatal(err)
	}
	return dir
}

// SwR-094: the compact text becomes valid questions and is much shorter than JSON.
func TestParseCompactFormatIsShorterThanJSON(t *testing.T) {
	b, probs := Parse(sample)
	if len(probs) != 0 {
		t.Fatalf("a correct round has no problems: %+v", probs)
	}
	if b.Phase != "brs" || len(b.Questions) != 5 {
		t.Fatalf("phase and questions: %s %d", b.Phase, len(b.Questions))
	}
	if q := b.Questions[1]; q.Type != "scale" || q.Min != 1 || q.Max != 5 || q.LowLabel != "It can wait" {
		t.Fatalf("scale parsed wrongly: %+v", q)
	}
	if q := b.Questions[2]; q.Points != 10 || len(q.Options) != 2 {
		t.Fatalf("points parsed wrongly: %+v", q)
	}
	if b.Questions[4].Type != "assumption" {
		t.Fatalf("an assumption is a ! line: %+v", b.Questions[4])
	}
	asJSON, _ := json.Marshal(b.Questions)
	if len(sample) >= len(asJSON) {
		t.Fatalf("the compact text (%d bytes) must be shorter than the same questions as JSON (%d bytes)", len(sample), len(asJSON))
	}
}

// SwR-094: every problem is reported at once, each with a fix for the agent.
func TestParseReportsEveryProblem(t *testing.T) {
	cases := map[string]string{
		"option without question": "- a | A\n",
		"too few options":         "? q1 single | Text\n- a | A\n",
		"repeated option value":   "? q1 single | Text\n- a | A\n- a | B\n",
		"scale range":             "? q1 scale one-five | Text\n",
		"points not a number":     "? q1 points many | Text\n- a | A\n- b | B\n",
		"unknown type":            "? q1 essay | Text\n",
		"missing text":            "? q1 single\n",
		"unknown field":           "? q1 short | Text\nmood: sad\n",
		"technical needs analogy": "? q1 short | Text\ntechnical\n",
		"empty":                   "\n",
	}
	for name, text := range cases {
		_, probs := Parse(text)
		if len(probs) == 0 {
			t.Errorf("%s: expected a problem", name)
			continue
		}
		for _, p := range probs {
			if p.Fix == "" || p.Reason == "" {
				t.Errorf("%s: a problem needs a reason and a fix: %+v", name, p)
			}
		}
	}
	_, probs := Parse("? a short | A\n? b essay | B\n? c single | C\n- x | X\n")
	if len(probs) < 2 {
		t.Errorf("all problems come back in one go, got %d", len(probs))
	}
}

func addRound(t *testing.T, dir string) {
	t.Helper()
	b, _ := Parse(sample)
	if _, err := Mutate(dir, func(st *Store, _ *state.State) error {
		st.Rounds = append(st.Rounds, Round{N: len(st.Rounds) + 1, Phase: "brs", Status: Draft, Questions: b.Questions})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// SwR-096: a good write leaves no temporary file and keeps the previous good copy.
func TestStoreWritesAtomicallyAndKeepsABackup(t *testing.T) {
	dir := project(t)
	addRound(t, dir)
	addRound(t, dir)
	entries, _ := os.ReadDir(filepath.Join(dir, state.Dir))
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("a temporary file was left behind: %s", e.Name())
		}
	}
	bak, err := os.ReadFile(Path(dir) + ".bak")
	if err != nil {
		t.Fatal("the previous good copy must be kept")
	}
	var old Store
	if json.Unmarshal(bak, &old) != nil || len(old.Rounds) != 1 {
		t.Fatalf("the backup is the previous version (1 round): %d", len(old.Rounds))
	}
	if s, _ := state.Load(dir); s.QuestionsSum == "" {
		t.Fatal("state.json keeps the fingerprint of the file")
	}
}

// SwR-096: a damaged file never blocks the agent.
func TestStoreRecoversFromDamage(t *testing.T) {
	dir := project(t)
	addRound(t, dir)
	addRound(t, dir)
	good, _ := os.ReadFile(Path(dir))

	// truncated file: the backup is used and the file is rewritten
	os.WriteFile(Path(dir), good[:len(good)/2], 0o644)
	rep, err := Mutate(dir, func(*Store, *state.State) error { return nil })
	if err != nil || rep == nil || rep.From != "backup" {
		t.Fatalf("a truncated file is restored from the backup: %v %+v", err, rep)
	}
	if st, r := Load(dir); r != nil || len(st.Rounds) == 0 {
		t.Fatalf("after the repair the file is clean: %+v %v", st, r)
	}

	// one invalid question among valid ones: only that one is set aside
	var st Store
	b, _ := os.ReadFile(Path(dir))
	json.Unmarshal(b, &st)
	st.Rounds[0].Questions = append(st.Rounds[0].Questions, state.Question{ID: "broken", Type: "single", Text: "x"})
	b, _ = json.Marshal(st)
	os.WriteFile(Path(dir), b, 0o644)
	rep, err = Mutate(dir, func(*Store, *state.State) error { return nil })
	if err != nil || rep == nil || rep.From != "salvage" || len(rep.Rejected) != 1 || rep.Rejected[0] != "broken" {
		t.Fatalf("the invalid question is rejected and the rest kept: %v %+v", err, rep)
	}
	if _, err := os.Stat(filepath.Join(dir, state.Dir, RejectedName)); err != nil {
		t.Fatal("rejected ids are kept aside, not lost")
	}
	got, _ := Load(dir)
	if q, _ := got.Find("brs-users"); q == nil {
		t.Fatal("valid questions stay")
	}

	// nothing recoverable: an empty store, reported, and the work can go on
	os.WriteFile(Path(dir), []byte("{not json"), 0o644)
	os.WriteFile(Path(dir)+".bak", []byte("also broken"), 0o644)
	rep, err = Mutate(dir, func(*Store, *state.State) error { return nil })
	if err != nil || rep == nil || rep.From != "empty" {
		t.Fatalf("with no copy left the store starts empty: %v %+v", err, rep)
	}

	// the file vanished although the project had one
	addRound(t, dir)
	os.Remove(Path(dir))
	os.Remove(Path(dir) + ".bak")
	if _, r := Load(dir); r == nil || r.From != "empty" {
		t.Fatalf("a missing file that should exist is reported: %+v", r)
	}
}

// SwR-096: reading never writes.
func TestReadingTheStoreChangesNothing(t *testing.T) {
	dir := project(t)
	addRound(t, dir)
	before, _ := os.ReadFile(Path(dir))
	os.WriteFile(Path(dir), before[:10], 0o644)
	damaged, _ := os.ReadFile(Path(dir))
	Load(dir)
	after, _ := os.ReadFile(Path(dir))
	if string(damaged) != string(after) {
		t.Fatal("a read must not rewrite the file; only commands that write repair it")
	}
}

// SwR-106: the compact answers, one line per question.
func TestAnswerLines(t *testing.T) {
	b, _ := Parse(sample)
	r := &Round{Questions: b.Questions, Status: Answered}
	s := state.New()
	set := func(id string, v any, src string) {
		s.SetAnswer(state.Answer{ID: id, Phase: "brs", Value: v, Source: src})
	}
	set("brs-users", "clients", state.SourceUser)
	set("brs-priority", 4, state.SourceUser)
	set("brs-budget", map[string]int{"speed": 3, "price": 7}, state.SourceUser)
	set("brs-name", "Luna \"Candles\"", state.SourceUser)
	set("brs-assume-1", map[string]any{"approved": false, "correction": "They must register"}, state.SourceUser)
	want := []string{
		"brs-users = clients",
		"brs-priority = 4",
		"brs-budget = price:7 speed:3",
		`brs-name = "Luna \"Candles\""`,
		`brs-assume-1 = no: "They must register"`,
	}
	got := Lines(r, s)
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("lines differ:\n%s\nwant:\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	s.SetAnswer(state.Answer{ID: "brs-users", Phase: "brs", Source: state.SourceDelegated})
	if l := Lines(r, s)[0]; l != "brs-users = delegate" {
		t.Fatalf("a delegated answer reads as delegate: %s", l)
	}
	s.SetAnswer(state.Answer{ID: "brs-users", Phase: "brs", Value: "other:A tiny shop", Source: state.SourceUser})
	if l := Lines(r, s)[0]; l != `brs-users = other: "A tiny shop"` {
		t.Fatalf("a free-text choice is marked: %s", l)
	}
}
