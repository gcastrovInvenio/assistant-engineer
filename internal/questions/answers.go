package questions

import (
	"fmt"
	"sort"
	"strings"

	"assistantengineer/internal/state"
)

// Lines turns the answers of a round into the compact text the agent reads:
// one line per question, ids as the agent wrote them.
//
//	brs-users = clientes
//	brs-goals = ventas, tiempo
//	brs-budget = precio:7 rapidez:3
//	brs-name = "Velas Luna"
//	brs-assume-1 = no: "Quiero que tengan que registrarse"
func Lines(r *Round, s *state.State) []string {
	var out []string
	for _, q := range r.Live() {
		_, a := s.FindAnswer(q.ID)
		switch {
		case a == nil:
			out = append(out, q.ID+" = (no answer)")
		case a.Source == state.SourceDelegated && a.Value == nil:
			out = append(out, q.ID+" = delegate")
		default:
			out = append(out, q.ID+" = "+format(q, a.Value))
		}
	}
	return out
}

func format(q state.Question, v any) string {
	switch x := v.(type) {
	case string:
		if t, ok := strings.CutPrefix(x, state.OtherPrefix); ok {
			return "other: " + quote(t)
		}
		if q.Type == "short" {
			return quote(x)
		}
		return x
	case []string:
		return joinList(x)
	case []any:
		var l []string
		for _, e := range x {
			l = append(l, fmt.Sprint(e))
		}
		return joinList(l)
	case float64:
		return fmt.Sprint(int(x))
	case int:
		return fmt.Sprint(x)
	case map[string]int:
		return pairs(x)
	case map[string]any:
		if _, ok := x["approved"]; ok {
			if ap, _ := x["approved"].(bool); ap {
				return "yes"
			}
			c, _ := x["correction"].(string)
			return "no: " + quote(c)
		}
		m := map[string]int{}
		for k, e := range x {
			if f, ok := e.(float64); ok {
				m[k] = int(f)
			}
		}
		return pairs(m)
	case struct {
		Approved   bool   `json:"approved"`
		Correction string `json:"correction"`
	}:
		if x.Approved {
			return "yes"
		}
		return "no: " + quote(x.Correction)
	}
	return fmt.Sprint(v)
}

func joinList(l []string) string {
	for i, e := range l {
		if t, ok := strings.CutPrefix(e, state.OtherPrefix); ok {
			l[i] = "other: " + quote(t)
		}
	}
	return strings.Join(l, ", ")
}

func pairs(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s:%d", k, m[k]))
	}
	return strings.Join(parts, " ")
}

func quote(s string) string {
	return `"` + strings.ReplaceAll(s, `"`, `\"`) + `"`
}
