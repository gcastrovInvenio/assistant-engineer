// Package questions keeps the interview questions: a compact text format the
// agent writes, the validation of every question, and a protected store
// (questions.json) that only the helper's commands write.
package questions

import (
	"fmt"
	"strconv"
	"strings"

	"assistantengineer/internal/state"
)

// Problem is one thing wrong with the text the agent sent. It is for the agent
// only: the user never sees it (the agent fixes it and tries again).
type Problem struct {
	Line   int    `json:"line,omitempty"`
	ID     string `json:"id,omitempty"`
	Reason string `json:"reason"`
	Msg    string `json:"message"`
	Fix    string `json:"fix"`
}

// Batch is what one call of `questions add` carries.
type Batch struct {
	Phase     string
	Title     string
	Questions []state.Question
}

// Parse reads the compact format:
//
//	# phase: brs
//	? id single | Question text
//	- value | Option label | optional hint
//	why: ...        analogy: ...    crucial: ...    detail: ...
//	proposal: value diagram: ...    technical       personal-data
//	? id scale 1-5 | Text | Low end | High end
//	? id points 10 | Text
//	? id short | Text
//	! id | A statement the user only confirms (an assumption)
//
// It never stops at the first problem: it reports all of them.
func Parse(text string) (*Batch, []Problem) {
	b := &Batch{}
	var probs []Problem
	var cur *state.Question
	curLine := 0
	flush := func() {
		if cur == nil {
			return
		}
		finish(cur, curLine, &probs)
		b.Questions = append(b.Questions, *cur)
		cur = nil
	}
	bad := func(line int, id, reason, msg, fix string) {
		probs = append(probs, Problem{Line: line, ID: id, Reason: reason, Msg: msg, Fix: fix})
	}
	for i, raw := range strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n") {
		n := i + 1
		line := strings.TrimSpace(raw)
		switch {
		case line == "":
		case strings.HasPrefix(line, "#"):
			k, v, ok := strings.Cut(strings.TrimSpace(strings.TrimLeft(line, "#")), ":")
			if !ok {
				continue // a plain comment
			}
			switch strings.ToLower(strings.TrimSpace(k)) {
			case "phase":
				b.Phase = strings.TrimSpace(v)
			case "title":
				b.Title = strings.TrimSpace(v)
			}
		case line[0] == '?' || line[0] == '!':
			flush()
			q, ps := header(line, n)
			probs = append(probs, ps...)
			cur, curLine = &q, n
		case line[0] == '-':
			if cur == nil {
				bad(n, "", "invalid-question", "an option line has no question above it", "Put each `- value | label` line right under its `?` line.")
				continue
			}
			parts := splitBar(strings.TrimSpace(line[1:]))
			if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
				bad(n, cur.ID, "invalid-question", "an option needs a value and a label", "Write options as `- value | Label`.")
				continue
			}
			o := state.Option{Value: parts[0], Label: parts[1]}
			if len(parts) > 2 {
				o.Hint = parts[2]
			}
			cur.Options = append(cur.Options, o)
		default:
			if cur == nil {
				bad(n, "", "invalid-question", "text before the first question", "Start every question with `?` (or `!` for an assumption).")
				continue
			}
			if ps := field(cur, line, n); ps != nil {
				probs = append(probs, *ps)
			}
		}
	}
	flush()
	if len(b.Questions) == 0 && len(probs) == 0 {
		probs = append(probs, Problem{Reason: "invalid-question", Msg: "no questions found", Fix: "Write at least one question, starting with `?`."})
	}
	return b, probs
}

// splitBar splits on " | " keeping the pieces trimmed; a bare "|" also splits.
func splitBar(s string) []string {
	parts := strings.Split(s, "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func header(line string, n int) (state.Question, []Problem) {
	var probs []Problem
	fail := func(id, msg, fix string) (state.Question, []Problem) {
		return state.Question{ID: id, Type: "short", Text: "x"}, append(probs, Problem{Line: n, ID: id, Reason: "invalid-question", Msg: msg, Fix: fix})
	}
	parts := splitBar(line[1:])
	head := strings.Fields(parts[0])
	if line[0] == '!' {
		if len(head) != 1 || len(parts) < 2 || parts[1] == "" {
			return fail(first(head), "an assumption needs an id and a text", "Write `! id | The statement`.")
		}
		return state.Question{ID: head[0], Type: "assumption", Text: strings.Join(parts[1:], " | ")}, nil
	}
	if len(head) < 2 || len(parts) < 2 || parts[1] == "" {
		return fail(first(head), "a question needs an id, a type and a text", "Write `? id type | Text`, for example `? brs-users single | Who will use it?`.")
	}
	q := state.Question{ID: head[0], Type: head[1], Text: parts[1]}
	switch q.Type {
	case "scale":
		q.Min, q.Max = 1, 5
		if len(head) > 2 {
			lo, hi, ok := strings.Cut(head[2], "-")
			a, e1 := strconv.Atoi(lo)
			z, e2 := strconv.Atoi(hi)
			if !ok || e1 != nil || e2 != nil {
				return fail(q.ID, "the scale range is not understood", "Write the range as `1-5`.")
			}
			q.Min, q.Max = a, z
		}
		if len(parts) > 2 {
			q.LowLabel = parts[2]
		}
		if len(parts) > 3 {
			q.HighLabel = parts[3]
		}
	case "points":
		if len(head) > 2 {
			t, err := strconv.Atoi(head[2])
			if err != nil || t < 2 {
				return fail(q.ID, "the number of points is not understood", "Write `points 10`.")
			}
			q.Points = t
		}
	}
	return q, nil
}

func first(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// field reads one optional line (why:, analogy:, ...) of the current question.
func field(q *state.Question, line string, n int) *Problem {
	low := strings.ToLower(line)
	switch low {
	case "technical":
		q.Technical = true
		return nil
	case "personal-data":
		q.PersonalData = true
		return nil
	case "required":
		q.Required = true
		return nil
	case "followup":
		q.Followup = true
		return nil
	}
	k, v, ok := strings.Cut(line, ":")
	if !ok {
		return &Problem{Line: n, ID: q.ID, Reason: "invalid-question", Msg: fmt.Sprintf("line %d is not understood", n),
			Fix: "Use `- value | label` for options and `why:`, `analogy:`, `crucial:`, `detail:`, `proposal:`, `diagram:` for the rest."}
	}
	v = strings.TrimSpace(v)
	switch strings.ToLower(strings.TrimSpace(k)) {
	case "why":
		q.Why = v
	case "analogy":
		q.Analogy = v
	case "crucial":
		q.Crucial = v
	case "detail":
		q.Detail = v
	case "diagram":
		q.Diagram = v
	case "proposal":
		q.Proposal = v
	default:
		return &Problem{Line: n, ID: q.ID, Reason: "invalid-question", Msg: fmt.Sprintf("unknown field %q", k),
			Fix: "Use only why, analogy, crucial, detail, proposal and diagram."}
	}
	return nil
}

// finish applies the rules every question must meet before it is stored.
func finish(q *state.Question, n int, probs *[]Problem) {
	seen := map[string]bool{}
	for _, o := range q.Options {
		if seen[o.Value] {
			*probs = append(*probs, Problem{Line: n, ID: q.ID, Reason: "invalid-question", Msg: "two options share the value " + o.Value, Fix: "Give each option its own value."})
		}
		seen[o.Value] = true
	}
	if err := q.Validate(); err != nil {
		reason := "invalid-question"
		if ve, ok := err.(*state.ValidationError); ok {
			reason = ve.Reason
		}
		fix := "Fix the question and send the whole round again."
		if reason == "missing-analogy" {
			fix = "Add `why:` and `analogy:` lines to this question."
		}
		*probs = append(*probs, Problem{Line: n, ID: q.ID, Reason: reason, Msg: err.Error(), Fix: fix})
	}
}
