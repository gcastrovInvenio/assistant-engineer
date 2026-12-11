package reqdoc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const brs = `# BRS
- **BR-01** (Must) The shop owner needs to sell candles online to reach customers.
- **BR-02** (Should) Orders must reach the owner the same day.
`

const strs = `# StRS
- **StR-01** (Must) The customer needs to choose a candle and pay.
  - Trace: BR-01
- **StR-02** (Should) The owner needs to see new orders.
  - Trace: BR-02
`

const srs = `# SRS
- **SwR-01** (Must) The software shall list the candles with price and photo.
  - Trace: SyR-01
  - Acceptance:
    - Given three candles exist, when the visitor opens the shop, then three cards are shown.
- **SwR-02** (Must) The software shall show the order in the owner's list.
  - Trace: SyR-02
`

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	p := filepath.Join(dir, "requirements", name)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestParseBothStyles(t *testing.T) {
	d, err := Parse(strings.NewReader("- **StR-03 (Debe):** El usuario necesita algo.\n- **SwR-1** (Must) Text here ok.\n  - Trace: SyR-2\n"), "x", "strs", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Reqs) != 2 || d.Reqs[0].Priority != "Debe" || d.Reqs[1].Priority != "Must" || d.Reqs[1].Trace[0] != "SyR-2" {
		t.Fatalf("%+v", d.Reqs)
	}
}

func TestPendingMarkersBlock(t *testing.T) { // INTENT §4
	for _, w := range []string{"TBD", "por definir", "to be defined", "???", "Por resolver"} {
		d, _ := Parse(strings.NewReader("- **BR-01** (Must) The price is "+w+" for now.\n"), "x", "brs", nil)
		if Errors(d.Issues) == 0 {
			t.Errorf("marker %q was not detected", w)
		}
	}
	d, _ := Parse(strings.NewReader("```\nTBD inside code\n```\n"), "x", "brs", nil)
	if len(d.Issues) != 0 {
		t.Error("code fences must be ignored")
	}
	d, _ = Parse(strings.NewReader("- **BR-01** (Must) A text that quotes `TBD` and `por definir` as examples only.\n"), "x", "brs", nil)
	if len(d.Issues) != 0 {
		t.Errorf("code spans must be ignored: %+v", d.Issues)
	}
	d, _ = Parse(strings.NewReader("- **BR-01** (Must) Todo el mundo puede ver todo el catálogo sin iniciar sesión.\n"), "x", "brs", nil)
	if len(d.Issues) != 0 {
		t.Errorf("the Spanish word 'todo' is not a marker: %+v", d.Issues)
	}
}

func TestLintTraceAndAcceptance(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "BRS.md", brs)
	write(t, dir, "StRS.md", strs)
	write(t, dir, "SRS.md", srs)
	set, err := Load(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	if e := Errors(Lint(set, "strs", OptionsFor("strs"))); e != 0 {
		t.Fatalf("strs should be clean, %d errors", e)
	}
	is := Lint(set, "srs", OptionsFor("srs"))
	codes := map[string]bool{}
	for _, i := range is {
		codes[i.Code] = true
	}
	if !codes["unknown-trace-target"] { // SyR-01 does not exist
		t.Error("unknown trace target not reported")
	}
	if !codes["missing-acceptance"] { // SwR-02 has none
		t.Error("missing acceptance not reported")
	}
}

func TestCoverageAndDescendants(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "BRS.md", brs)
	write(t, dir, "StRS.md", strs[:strings.Index(strs, "- **StR-02**")])
	set, _ := Load(dir, nil)
	cov := Coverage(set)
	if len(cov) != 1 || cov[0].ID != "BR-02" {
		t.Fatalf("BR-02 has no StR below it: %+v", cov)
	}
	if d := set.Descendants("BR-01"); len(d) != 1 || d[0] != "StR-01" {
		t.Fatalf("%v", d)
	}
}

func TestLevelSkipIsRejected(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "BRS.md", brs)
	write(t, dir, "SyRS.md", "- **SyR-01** (Must) The system shall do a thing.\n  - Trace: BR-01\n")
	set, _ := Load(dir, nil)
	found := false
	for _, i := range Lint(set, "syrs", OptionsFor("syrs")) {
		if i.Code == "trace-skips-level" {
			found = true
		}
	}
	if !found {
		t.Fatal("SyR tracing straight to BR must be rejected")
	}
}

func TestOtherIdentifiersAreNotRequirements(t *testing.T) {
	d, _ := Parse(strings.NewReader("- **R-01:** A constraint of the project.\n- **C-02** (Must) Another note kind.\n- **StR-01** (Must) A real need of the user.\n"), "x", "strs", nil)
	if len(d.Reqs) != 1 || d.Reqs[0].ID != "StR-01" {
		t.Fatalf("%+v", d.Reqs)
	}
}

func TestLintRejectsToBeApproved(t *testing.T) { // SwR-088
	for _, w := range []string{"Por aprobar", "pending approval", "to be approved", "Pendiente de aprobación"} {
		d, _ := Parse(strings.NewReader("- **BR-01** (Must) The owner needs candles. Status: "+w+"\n"), "x", "brs", nil)
		if Errors(d.Issues) == 0 {
			t.Errorf("%q must block the document", w)
		}
	}
}
