package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"assistantengineer/internal/state"
)

// The tests never start the local page; the ones about the page do it on
// purpose with their own App.
func TestMain(m *testing.M) {
	os.Setenv("AE_UI", "off")
	os.Exit(m.Run())
}

// compact turns a JSON batch of questions into the compact text the agent
// writes, so the older fixtures keep working.
func compact(body string) string {
	if !strings.HasPrefix(strings.TrimSpace(body), "{") {
		return body
	}
	var qf struct {
		Phase     string           `json:"phase"`
		Questions []state.Question `json:"questions"`
	}
	if err := json.Unmarshal([]byte(body), &qf); err != nil {
		return body // not a batch: the command reports the problem itself
	}
	var b strings.Builder
	if qf.Phase != "" {
		fmt.Fprintf(&b, "# phase: %s\n", qf.Phase)
	}
	for _, q := range qf.Questions {
		if q.Type == "assumption" {
			fmt.Fprintf(&b, "! %s | %s\n", q.ID, q.Text)
			continue
		}
		head := q.ID + " " + q.Type
		switch q.Type {
		case "scale":
			if q.Min != 0 || q.Max != 0 {
				head += fmt.Sprintf(" %d-%d", q.Min, q.Max)
			}
		case "points":
			if q.Points != 0 {
				head += fmt.Sprintf(" %d", q.Points)
			}
		}
		fmt.Fprintf(&b, "? %s | %s", head, q.Text)
		if q.Type == "scale" && (q.LowLabel != "" || q.HighLabel != "") {
			fmt.Fprintf(&b, " | %s | %s", q.LowLabel, q.HighLabel)
		}
		b.WriteString("\n")
		for _, o := range q.Options {
			fmt.Fprintf(&b, "- %s | %s\n", o.Value, o.Label)
		}
		for k, v := range map[string]string{"why": q.Why, "analogy": q.Analogy, "crucial": q.Crucial, "detail": q.Detail, "diagram": q.Diagram} {
			if v != "" {
				fmt.Fprintf(&b, "%s: %s\n", k, v)
			}
		}
		if p, ok := q.Proposal.(string); ok && p != "" {
			fmt.Fprintf(&b, "proposal: %s\n", p)
		}
		if q.Technical {
			b.WriteString("technical\n")
		}
		if q.PersonalData {
			b.WriteString("personal-data\n")
		}
	}
	return b.String()
}
