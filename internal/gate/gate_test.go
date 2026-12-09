package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"assistantengineer/internal/state"
)

func setup(t *testing.T) (string, *state.State) {
	dir := t.TempDir()
	s := state.New()
	s.Size, s.SizeConfirmed = "small", true
	p := filepath.Join(dir, "requirements")
	os.MkdirAll(p, 0o755)
	os.WriteFile(filepath.Join(p, "BRS.md"), []byte("- **BR-01** (Must) The owner needs to sell candles online to reach customers.\n"), 0o644)
	return dir, s
}

func attestAll(t *testing.T, s *state.State, phase string) {
	cl, _ := LoadChecklist(phase)
	for _, it := range cl.Items {
		if it.Kind == "agent" {
			if err := Attest(s, phase, it.ID, "pass", "checked"); err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestApprovalNeedsAwaitingGateAndQuote(t *testing.T) { // SwR-012
	dir, s := setup(t)
	if err := Approve(dir, s, "brs", "yes"); err == nil {
		t.Fatal("a phase that is not awaiting approval cannot be approved")
	}
	if _, err := RequestApproval(dir, s, "brs"); err == nil {
		t.Fatal("the request must fail while judgement items are not attested")
	}
	attestAll(t, s, "brs")
	if _, err := RequestApproval(dir, s, "brs"); err != nil {
		t.Fatal(err)
	}
	if err := Approve(dir, s, "brs", ""); err == nil {
		t.Fatal("approval without the user's words must be refused")
	}
	// the document gets a pending marker after the request: approval must notice
	os.WriteFile(filepath.Join(dir, "requirements", "BRS.md"), []byte("- **BR-01** (Must) The price is to be defined later.\n"), 0o644)
	if err := Approve(dir, s, "brs", "yes"); err == nil || s.Phases["brs"].Status != state.StatusOpen {
		t.Fatalf("approval must re-check the gate and reopen the phase: %v / %s", err, s.Phases["brs"].Status)
	}
	os.WriteFile(filepath.Join(dir, "requirements", "BRS.md"), []byte("- **BR-01** (Must) The owner needs to sell candles online to reach customers.\n"), 0o644)
	if _, err := RequestApproval(dir, s, "brs"); err != nil {
		t.Fatal(err)
	}
	if err := Approve(dir, s, "brs", "yes, approved"); err != nil {
		t.Fatal(err)
	}
	if s.Phases["strs"].Status != state.StatusOpen || s.Phase != "strs" {
		t.Fatal("the next phase must open after approval")
	}
}

func TestAttestationRules(t *testing.T) { // SwR-010
	_, s := setup(t)
	if err := Attest(s, "brs", "problem-and-goal", "pass", ""); err == nil {
		t.Error("a pass without a note must be refused")
	}
	if err := Attest(s, "brs", "document-clean", "pass", "x"); err == nil {
		t.Error("an automatic item cannot be attested")
	}
	if err := Attest(s, "brs", "no-such-item", "pass", "x"); err == nil {
		t.Error("unknown item must be refused")
	}
	if err := Attest(s, "brs", "problem-and-goal", "maybe", "x"); err == nil {
		t.Error("only pass or fail")
	}
	if err := Attest(s, "brs", "problem-and-goal", "fail", ""); err != nil {
		t.Errorf("a fail needs no note: %v", err)
	}
}

func TestPendingMarkerFailsTheGate(t *testing.T) { // SwR-031
	dir, s := setup(t)
	os.WriteFile(filepath.Join(dir, "requirements", "BRS.md"), []byte("- **BR-01** (Must) The price is por definir.\n"), 0o644)
	attestAll(t, s, "brs")
	rep, err := Check(dir, s, "brs")
	if err != nil || rep.Passed {
		t.Fatalf("a pending marker must fail the gate: %v %+v", err, rep)
	}
	found := false
	for _, i := range rep.Issues {
		found = found || (i.Code == "pending-marker" && i.Line == 1)
	}
	if !found || !strings.Contains(rep.Message, "locked") {
		t.Fatalf("the failing line must be named and the next phase stay locked: %+v", rep)
	}
}

func TestEveryChecklistLoads(t *testing.T) {
	for _, p := range state.DocPhases {
		cl, err := LoadChecklist(p)
		if err != nil || len(cl.Items) < 5 {
			t.Errorf("%s: %v", p, err)
		}
		ids := map[string]bool{}
		for _, it := range cl.Items {
			if ids[it.ID] || (it.Kind != "auto" && it.Kind != "agent") || it.Text == "" {
				t.Errorf("%s: bad item %+v", p, it)
			}
			ids[it.ID] = true
		}
	}
	cl, _ := LoadChecklist("brs")
	has := false
	for _, it := range cl.Items {
		has = has || it.ID == "reference-products" // SwR-037
	}
	if !has {
		t.Error("the BRS checklist must ask about reference products")
	}
}
