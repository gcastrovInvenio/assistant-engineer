// Package board relates what the user asked for to the tests that prove it
// (StR-28) and decides whether the product can be called finished (StR-11).
package board

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/state"
)

const (
	Pass    = "pass"
	Fail    = "fail"
	Pending = "pending"
)

type Test struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Covers  []string `json:"covers"`
	Status  string   `json:"status"`
	Explain string   `json:"explain,omitempty"` // plain-language reason when it fails (StR-23)
}

type Results struct {
	RecordedAt string `json:"recordedAt"`
	Tests      []Test `json:"tests"`
}

type Row struct {
	ID           string   `json:"id"`
	Text         string   `json:"text"`
	Status       string   `json:"status"`
	Requirements []string `json:"requirements,omitempty"`
	Tests        []Test   `json:"tests,omitempty"`
}

type Board struct {
	Rows     []Row    `json:"rows"`
	Pass     int      `json:"pass"`
	Fail     int      `json:"fail"`
	Pending  int      `json:"pending"`
	Finished bool     `json:"finished"`
	Problems []string `json:"problems,omitempty"`
}

func resultsPath(project string) string {
	return filepath.Join(project, state.Dir, "results.json")
}

// TestsFile is where the tests of the product are listed, one entry per test
// with the software requirements it covers (SwR-040).
const TestsFile = "requirements/tests.json"

type stored struct {
	Results []Test `json:"results"`
}

// LoadTests reads the list of tests assigned to requirements.
func LoadTests(project string) ([]Test, error) {
	b, err := os.ReadFile(filepath.Join(project, TestsFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var d struct {
		Tests []Test `json:"tests"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, fmt.Errorf("%s is not valid JSON: %w", TestsFile, err)
	}
	return d.Tests, nil
}

func loadStored(project string) (*stored, error) {
	b, err := os.ReadFile(resultsPath(project))
	if errors.Is(err, os.ErrNotExist) {
		return &stored{}, nil
	}
	if err != nil {
		return nil, err
	}
	var r stored
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// LoadResults merges the listed tests with the recorded results: a test that
// was never run is pending.
func LoadResults(project string) (*Results, error) {
	defs, err := LoadTests(project)
	if err != nil {
		return nil, err
	}
	st, err := loadStored(project)
	if err != nil {
		return nil, err
	}
	rec := map[string]Test{}
	for _, t := range st.Results {
		rec[t.ID] = t
	}
	out := &Results{}
	for _, d := range defs {
		d.Status, d.Explain = Pending, ""
		if r, ok := rec[d.ID]; ok {
			d.Status, d.Explain = r.Status, r.Explain
		}
		out.Tests = append(out.Tests, d)
	}
	return out, nil
}

// RecordResult stores the result of one test. A failure needs an explanation
// in plain words (SwR-043).
func RecordResult(project, id, status, plain string) error {
	defs, err := LoadTests(project)
	if err != nil {
		return err
	}
	known := false
	for _, d := range defs {
		known = known || d.ID == id
	}
	if !known {
		return &state.ValidationError{Reason: "unknown-test", Msg: fmt.Sprintf("the test %s is not listed in %s", id, TestsFile)}
	}
	if status != Pass && status != Fail {
		return &state.ValidationError{Reason: "invalid-result", Msg: "the result must be pass or fail"}
	}
	if status == Fail && plain == "" {
		return &state.ValidationError{Reason: "missing-plain-explanation", Msg: "the test failed: add a plain-language explanation of what is wrong, without technical terms"}
	}
	st, err := loadStored(project)
	if err != nil {
		return err
	}
	rec := Test{ID: id, Status: status, Explain: plain}
	replaced := false
	for i := range st.Results {
		if st.Results[i].ID == id {
			st.Results[i], replaced = rec, true
		}
	}
	if !replaced {
		st.Results = append(st.Results, rec)
	}
	if err := os.MkdirAll(filepath.Join(project, state.Dir), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	tmp := resultsPath(project) + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, resultsPath(project))
}

// Untested lists the software requirements that no listed test covers.
func Untested(set *reqdoc.Set, tests []Test) []string {
	covered := map[string]bool{}
	for _, t := range tests {
		for _, c := range t.Covers {
			covered[c] = true
		}
	}
	var out []string
	if d := set.Docs["srs"]; d != nil {
		for _, r := range d.Reqs {
			if !covered[r.ID] {
				out = append(out, r.ID)
			}
		}
	}
	return out
}

// Summary is one plain line per thing the user asked for (SwR-045).
type SummaryLine struct {
	Asked  string   `json:"asked"`
	Built  []string `json:"built"`
	Status string   `json:"status"`
	Line   string   `json:"line"`
}

func Summary(b *Board) []SummaryLine {
	out := []SummaryLine{}
	for _, r := range b.Rows {
		built := r.Requirements
		if built == nil {
			built = []string{}
		}
		out = append(out, SummaryLine{Asked: r.Text, Built: built, Status: r.Status,
			Line: fmt.Sprintf("Asked: %s | Built: %v | Status: %s", r.Text, built, r.Status)})
	}
	return out
}

func rollup(ts []Test, required bool) string {
	if len(ts) == 0 {
		return Pending
	}
	pass := 0
	for _, t := range ts {
		switch t.Status {
		case Fail:
			return Fail
		case Pass:
			pass++
		}
	}
	if pass == len(ts) {
		return Pass
	}
	return Pending
}

// Build computes the traffic-light board. Rows are the stakeholder needs (what
// the user asked for); their status comes from the tests of the software
// requirements below them.
func Build(set *reqdoc.Set, res *Results) *Board {
	b := &Board{}
	byReq := map[string][]Test{}
	for _, t := range res.Tests {
		for _, c := range t.Covers {
			byReq[c] = append(byReq[c], t)
		}
	}
	var top []reqdoc.Req
	if d := set.Docs["strs"]; d != nil {
		top = d.Reqs
	}
	if len(top) == 0 && set.Docs["srs"] != nil {
		top = set.Docs["srs"].Reqs
	}
	for _, r := range top {
		row := Row{ID: r.ID, Text: r.Text}
		ids := append([]string{r.ID}, set.Descendants(r.ID)...)
		seen := map[string]bool{}
		var swr []string
		for _, id := range ids {
			if reqdoc.LevelOf(id) == 3 {
				swr = append(swr, id)
			}
			for _, t := range byReq[id] {
				if !seen[t.ID] {
					seen[t.ID] = true
					row.Tests = append(row.Tests, t)
				}
			}
		}
		sort.Strings(swr)
		row.Requirements = swr
		row.Status = rollup(row.Tests, true)
		switch row.Status {
		case Pass:
			b.Pass++
		case Fail:
			b.Fail++
		default:
			b.Pending++
		}
		b.Rows = append(b.Rows, row)
	}
	// every software requirement needs at least one passing test
	if d := set.Docs["srs"]; d != nil {
		for _, r := range d.Reqs {
			if rollup(byReq[r.ID], true) != Pass {
				b.Problems = append(b.Problems, fmt.Sprintf("%s is not proven yet (%s)", r.ID, rollup(byReq[r.ID], true)))
			}
		}
	} else {
		b.Problems = append(b.Problems, "there is no software requirements document")
	}
	b.Finished = len(b.Problems) == 0 && b.Fail == 0 && b.Pending == 0 && len(b.Rows) > 0
	return b
}
