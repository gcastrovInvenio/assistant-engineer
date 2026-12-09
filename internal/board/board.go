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

// LoadResults reads the recorded test results; missing means no tests yet.
func LoadResults(project string) (*Results, error) {
	b, err := os.ReadFile(resultsPath(project))
	if errors.Is(err, os.ErrNotExist) {
		return &Results{}, nil
	}
	if err != nil {
		return nil, err
	}
	var r Results
	return &r, json.Unmarshal(b, &r)
}

// Record validates and stores test results.
func Record(project string, set *reqdoc.Set, in []Test) (*Results, error) {
	by := set.ByID()
	seen := map[string]bool{}
	for i := range in {
		t := &in[i]
		if t.ID == "" || t.Name == "" {
			return nil, fmt.Errorf("test #%d needs an id and a name", i+1)
		}
		if seen[t.ID] {
			return nil, fmt.Errorf("test id %s appears twice", t.ID)
		}
		seen[t.ID] = true
		if t.Status != Pass && t.Status != Fail && t.Status != Pending {
			return nil, fmt.Errorf("test %s: status must be pass, fail or pending", t.ID)
		}
		if len(t.Covers) == 0 {
			return nil, fmt.Errorf("test %s covers no requirement", t.ID)
		}
		for _, c := range t.Covers {
			if _, ok := by[c]; !ok {
				return nil, fmt.Errorf("test %s covers %s, which does not exist", t.ID, c)
			}
		}
		if t.Status == Fail && t.Explain == "" {
			return nil, fmt.Errorf("test %s failed: add a plain-language explanation of what is wrong, without technical terms", t.ID)
		}
	}
	r := &Results{RecordedAt: state.Now(), Tests: in}
	if err := os.MkdirAll(filepath.Join(project, state.Dir), 0o755); err != nil {
		return nil, err
	}
	b, _ := json.MarshalIndent(r, "", "  ")
	return r, os.WriteFile(resultsPath(project), b, 0o644)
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
