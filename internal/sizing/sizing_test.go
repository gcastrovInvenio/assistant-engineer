package sizing

import (
	"testing"

	"assistantengineer/internal/state"
)

func TestClassify(t *testing.T) {
	three := state.Signals{UsersOver1000: true, SensitiveData: true, LegalProcesses: true}
	one := state.Signals{SensitiveData: true}
	cases := []struct {
		name   string
		months float64
		sig    state.Signals
		want   string
		budget int
	}{
		{"short, no signals", 2, state.Signals{}, "small", 7},
		{"exactly 3 months, one signal", 3, one, "small", 7},
		{"3 signals but short", 1, three, "large", 20},
		{"just over 3 months, none", 3.5, state.Signals{}, "medium", 10},
		{"5.9 months", 5.9, one, "medium", 10},
		{"exactly 6 months", 6, state.Signals{}, "large", 20},
		{"8 months", 8, one, "large", 20},
	}
	for _, c := range cases {
		got := Classify(c.months, c.sig)
		if got.Size != c.want || got.Budget != c.budget {
			t.Errorf("%s: got %s/%d want %s/%d", c.name, got.Size, got.Budget, c.want, c.budget)
		}
		if len(got.Reasons) == 0 {
			t.Errorf("%s: no reasons given", c.name)
		}
	}
}
