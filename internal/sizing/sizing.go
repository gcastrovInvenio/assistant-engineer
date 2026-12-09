// Package sizing classifies a project as small, medium or large (StR-03).
//
// Rules, taken from the stakeholder requirements:
//   - large:  lasts 6 months or more, OR meets 3 or more signals
//   - medium: lasts more than 3 and less than 6 months (and fewer than 3 signals)
//   - small:  lasts 3 months or less AND meets fewer than 3 signals
package sizing

import (
	"fmt"

	"assistantengineer/internal/state"
)

type Result struct {
	Size    string   `json:"size"`
	Signals int      `json:"signals"`
	Reasons []string `json:"reasons"`
	Budget  int      `json:"questionsPerPhase"`
}

// Count returns how many of the five signals are met and their names.
func Count(s state.Signals) (int, []string) {
	var names []string
	add := func(ok bool, n string) {
		if ok {
			names = append(names, n)
		}
	}
	add(s.UsersOver1000, "more than 1000 users")
	add(s.ComplexArchitecture, "complex architecture")
	add(s.SensitiveData, "sensitive data")
	add(s.LegalProcesses, "legal processes")
	add(s.ManualLabor, "manual labour")
	return len(names), names
}

// Classify applies the rules. months is the approximate duration.
func Classify(months float64, sig state.Signals) Result {
	n, names := Count(sig)
	r := Result{Signals: n}
	switch {
	case months >= 6:
		r.Size = "large"
		r.Reasons = append(r.Reasons, fmt.Sprintf("it lasts %.4g months (6 or more)", months))
	case n >= 3:
		r.Size = "large"
	case months > 3:
		r.Size = "medium"
		r.Reasons = append(r.Reasons, fmt.Sprintf("it lasts %.4g months (more than 3, less than 6)", months))
	default:
		r.Size = "small"
		r.Reasons = append(r.Reasons, fmt.Sprintf("it lasts %.4g months (3 or fewer)", months))
	}
	if n > 0 {
		r.Reasons = append(r.Reasons, fmt.Sprintf("%d signal(s): %v", n, names))
	} else {
		r.Reasons = append(r.Reasons, "no signals met")
	}
	r.Budget = state.Budget(r.Size)
	return r
}

// ComplexReasons lists the conditions that make an architecture complex.
var ComplexReasons = []string{
	"dedicated server",
	"real-time data",
	"external services that need special approved permissions",
	"cloud services",
}
