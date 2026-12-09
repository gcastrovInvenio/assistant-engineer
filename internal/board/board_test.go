package board

import (
	"os"
	"path/filepath"
	"testing"

	"assistantengineer/internal/reqdoc"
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

func TestBoardStatusesAndFinished(t *testing.T) { // StR-28, StR-11
	dir, set := project(t)
	if _, err := Record(dir, set, []Test{
		{ID: "T1", Name: "pay works", Covers: []string{"SwR-01"}, Status: Pass},
		{ID: "T2", Name: "orders list", Covers: []string{"SwR-02"}, Status: Fail, Explain: "The list stays empty after an order is placed."},
	}); err != nil {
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
	res.Tests[1].Status, res.Tests[1].Explain = Pass, ""
	if b := Build(set, res); !b.Finished || b.Pass != 2 {
		t.Fatalf("all passing should be finished: %+v", b)
	}
}

func TestPendingWhenNoTest(t *testing.T) {
	dir, set := project(t)
	Record(dir, set, []Test{{ID: "T1", Name: "pay", Covers: []string{"SwR-01"}, Status: Pass}})
	res, _ := LoadResults(dir)
	b := Build(set, res)
	if b.Rows[1].Status != Pending || b.Finished {
		t.Fatalf("a need without tests is pending, not finished: %+v", b)
	}
}

func TestRecordValidation(t *testing.T) { // StR-23
	dir, set := project(t)
	bad := [][]Test{
		{{ID: "T", Name: "n", Covers: []string{"SwR-01"}, Status: Fail}},    // no explanation
		{{ID: "T", Name: "n", Covers: []string{"SwR-99"}, Status: Pass}},    // unknown
		{{ID: "T", Name: "n", Status: Pass}},                                // covers nothing
		{{ID: "T", Name: "n", Covers: []string{"SwR-01"}, Status: "maybe"}}, // bad status
	}
	for i, in := range bad {
		if _, err := Record(dir, set, in); err == nil {
			t.Errorf("case %d should be rejected", i)
		}
	}
}
