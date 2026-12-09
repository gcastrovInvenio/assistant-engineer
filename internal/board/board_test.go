package board

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/state"
)

func project(t *testing.T) (string, *reqdoc.Set) {
	dir := t.TempDir()
	w := func(n, body string) {
		p := filepath.Join(dir, "requirements", n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(body), 0o644)
	}
	w("BRS.md", "- **BR-01** (Must) Sell candles online to reach customers.\n")
	w("StRS.md", "- **StR-01** (Must) Customers need to pay for a candle.\n  - Trace: BR-01\n- **StR-02** (Must) The owner needs to see orders.\n  - Trace: BR-01\n")
	w("SyRS.md", "- **SyR-01** (Must) The system shall take payments.\n  - Trace: StR-01\n- **SyR-02** (Must) The system shall list orders.\n  - Trace: StR-02\n")
	w("SRS.md", "- **SwR-01** (Must) The software shall charge the card.\n  - Trace: SyR-01\n  - Acceptance:\n    - Given a cart, when paying, then the card is charged.\n- **SwR-02** (Must) The software shall show orders.\n  - Trace: SyR-02\n  - Acceptance:\n    - Given an order, when the owner opens the list, then it appears.\n")
	set, err := reqdoc.Load(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	return dir, set
}

func listTests(t *testing.T, dir string, body string) {
	t.Helper()
	os.WriteFile(filepath.Join(dir, "requirements", "tests.json"), []byte(body), 0o644)
}

const twoTests = `{"tests":[{"id":"T1","name":"pay works","covers":["SwR-01"]},{"id":"T2","name":"orders list","covers":["SwR-02"]}]}`

func TestBoardStatusesAndFinished(t *testing.T) { // SwR-041, SwR-042, SwR-073
	dir, set := project(t)
	listTests(t, dir, twoTests)
	if err := RecordResult(dir, "T1", Pass, ""); err != nil {
		t.Fatal(err)
	}
	if err := RecordResult(dir, "T2", Fail, "The list stays empty after an order is placed."); err != nil {
		t.Fatal(err)
	}
	res, _ := LoadResults(dir)
	b := Build(set, res)
	if b.Rows[0].Status != Pass || b.Rows[1].Status != Fail {
		t.Fatalf("%+v", b.Rows)
	}
	if b.Finished {
		t.Fatal("a failing test means the product is NOT finished")
	}
	if err := RecordResult(dir, "T2", Pass, ""); err != nil {
		t.Fatal(err)
	}
	res, _ = LoadResults(dir)
	if b := Build(set, res); !b.Finished || b.Pass != 2 {
		t.Fatalf("all passing should be finished: %+v", b)
	}
}

func TestMixedTestsOfOneRequirementFail(t *testing.T) { // SwR-041
	dir, set := project(t)
	listTests(t, dir, `{"tests":[{"id":"T1","name":"a","covers":["SwR-01"]},{"id":"T2","name":"b","covers":["SwR-01"]},{"id":"T3","name":"c","covers":["SwR-02"]}]}`)
	RecordResult(dir, "T1", Pass, "")
	RecordResult(dir, "T2", Fail, "It charges twice.")
	res, _ := LoadResults(dir)
	if b := Build(set, res); b.Rows[0].Status != Fail || b.Rows[1].Status != Pending {
		t.Fatalf("one failing test makes the need fail; no result makes it pending: %+v", b.Rows)
	}
}

func TestPendingWhenNoTest(t *testing.T) { // SwR-040
	dir, set := project(t)
	listTests(t, dir, `{"tests":[{"id":"T1","name":"pay","covers":["SwR-01"]}]}`)
	RecordResult(dir, "T1", Pass, "")
	res, _ := LoadResults(dir)
	b := Build(set, res)
	if b.Rows[1].Status != Pending || b.Finished {
		t.Fatalf("a need without tests is pending, not finished: %+v", b)
	}
	tests, _ := LoadTests(dir)
	if u := Untested(set, tests); len(u) != 1 || u[0] != "SwR-02" {
		t.Fatalf("SwR-02 has no test: %v", u)
	}
}

func TestRecordValidation(t *testing.T) { // SwR-043
	dir, _ := project(t)
	listTests(t, dir, twoTests)
	for name, args := range map[string][3]string{
		"fail without explanation": {"T1", Fail, ""},
		"unknown test":             {"T9", Pass, ""},
		"bad result":               {"T1", "maybe", ""},
	} {
		if err := RecordResult(dir, args[0], args[1], args[2]); err == nil {
			t.Errorf("%s should be rejected", name)
		}
	}
	err := RecordResult(dir, "T1", Fail, "")
	var ve *state.ValidationError
	if !errors.As(err, &ve) || ve.Reason != "missing-plain-explanation" {
		t.Fatalf("expected the reason missing-plain-explanation, got %v", err)
	}
}

func TestSummaryHasOneLinePerNeed(t *testing.T) { // SwR-045
	dir, set := project(t)
	listTests(t, dir, twoTests)
	res, _ := LoadResults(dir)
	if lines := Summary(Build(set, res)); len(lines) != 2 || lines[0].Asked == "" || len(lines[0].Built) == 0 || lines[0].Status != Pending {
		t.Fatalf("%+v", lines)
	}
}
