package reqdoc

import (
	"fmt"
	"regexp"
	"strings"
)

var vague = regexp.MustCompile(`(?i)\b(fast|quick(ly)?|easy|easily|user-friendly|intuitive|robust|flexible|modern|etc\.?|and/or|as appropriate|if possible|rápid[oa]s?|fácil(mente)?|intuitiv[oa]s?|robust[oa]s?|flexible|moderno|y/o|si es posible|según corresponda|rapide|facile|schnell|einfach)\b`)

var gwt = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\b(given|dado|dada|dados|dadas|étant donné|dato|angenommen)\b`),
	regexp.MustCompile(`(?i)\b(when|cuando|quand|quando|wenn)\b`),
	regexp.MustCompile(`(?i)\b(then|entonces|alors|então|allora|dann)\b`),
}

// Options tunes the checks of one phase.
type Options struct {
	RequireTrace      bool // every requirement must trace one level up
	RequireAcceptance bool // every requirement needs acceptance criteria
}

// OptionsFor returns the checks that apply to a phase.
func OptionsFor(phase string) Options {
	switch phase {
	case "brs":
		return Options{}
	case "strs":
		return Options{RequireTrace: true}
	case "syrs":
		return Options{RequireTrace: true}
	case "srs":
		return Options{RequireTrace: true, RequireAcceptance: true}
	}
	return Options{}
}

// Lint checks one document against the whole set (needed to resolve traces).
func Lint(set *Set, phase string, opt Options) []Issue {
	d := set.Docs[phase]
	if d == nil {
		return []Issue{{Severity: "error", Code: "missing-document", File: FileFor(phase), Message: "the document does not exist yet"}}
	}
	issues := append([]Issue{}, d.Issues...)
	if len(d.Reqs) == 0 {
		issues = append(issues, Issue{Severity: "error", Code: "no-requirements", File: d.File,
			Message: "no requirement found; each one must start with a bold identifier such as **" + Levels[levelOfPhase(phase)].Prefix + "-01**"})
	}
	by := set.ByID()
	seen := map[string]int{}
	wantLevel := levelOfPhase(phase)
	for _, r := range d.Reqs {
		add := func(sev, code, msg string) {
			issues = append(issues, Issue{Severity: sev, Code: code, ID: r.ID, File: r.File, Line: r.Line, Message: msg})
		}
		seen[r.ID]++
		if seen[r.ID] == 2 {
			add("error", "duplicate-id", "identifier used more than once")
		}
		if r.Level != wantLevel {
			add("error", "wrong-prefix", fmt.Sprintf("this document uses the prefix %s-", Levels[wantLevel].Prefix))
		}
		if r.Priority == "" {
			add("error", "missing-priority", "no priority (for example Must or Should) after the identifier")
		}
		if len(strings.Fields(r.Text)) < 3 {
			add("error", "empty-text", "the requirement has no meaningful text")
		}
		if n := len(strings.Fields(r.Text)); n > 45 {
			add("warning", "too-long", fmt.Sprintf("%d words: a requirement should state one thing; consider splitting it", n))
		}
		if m := vague.FindString(r.Text); m != "" {
			add("warning", "vague-word", fmt.Sprintf("%q is hard to verify; say how it is measured or observed", m))
		}
		if opt.RequireTrace && wantLevel > 0 {
			if len(r.Trace) == 0 {
				add("error", "missing-trace", "no `Trace:` line pointing to a requirement of the level above")
			}
			for _, t := range r.Trace {
				up, ok := by[t]
				switch {
				case !ok:
					add("error", "unknown-trace-target", fmt.Sprintf("%s does not exist", t))
				case up.Level != wantLevel-1:
					add("error", "trace-skips-level", fmt.Sprintf("%s is not in the level directly above (%s-)", t, Levels[wantLevel-1].Prefix))
				}
			}
		}
		for _, ref := range r.References {
			if missing := missingReferenceParts(d, ref); len(missing) > 0 {
				add("error", "missing-reference-section", fmt.Sprintf("the reference %q needs a section with the headings How it works, What is adapted and What is discarded; missing: %s", ref, strings.Join(missing, ", ")))
			}
		}
		if opt.RequireAcceptance {
			if len(r.Acceptance) == 0 {
				add("error", "missing-acceptance", "no `Acceptance:` criteria")
			}
			for _, a := range r.Acceptance {
				if !followsGWT(a) {
					add("error", "acceptance-not-gwt", "acceptance item must contain Given, When and Then, in that order: "+shorten(a, 50))
				}
			}
		}
	}
	return issues
}

func levelOfPhase(phase string) int {
	for i, l := range Levels {
		if l.Phase == phase {
			return i
		}
	}
	return 0
}

func shorten(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// Errors counts the blocking issues.
func Errors(is []Issue) int {
	n := 0
	for _, i := range is {
		if i.Severity == "error" {
			n++
		}
	}
	return n
}

// ---- traceability ----

type Row struct {
	ID        string   `json:"id"`
	Level     string   `json:"level"`
	Text      string   `json:"text"`
	TracesUp  []string `json:"tracesUp"`
	CoveredBy []string `json:"coveredBy"`
}

// Coverage reports requirements with nothing below them in documents that
// already exist (a requirement nobody implements is a gap).
func Coverage(set *Set) []Issue {
	var out []Issue
	ch := set.Children()
	for i, l := range Levels[:len(Levels)-1] {
		_ = i
		d := set.Docs[l.Phase]
		next := set.Docs[Levels[levelOfPhase(l.Phase)+1].Phase]
		if d == nil || next == nil {
			continue
		}
		for _, r := range d.Reqs {
			if len(ch[r.ID]) == 0 {
				out = append(out, Issue{Severity: "error", Code: "uncovered", ID: r.ID, File: r.File, Line: r.Line,
					Message: fmt.Sprintf("no requirement in the next document traces to %s", r.ID)})
			}
		}
	}
	return out
}

// Matrix lists every requirement with its upward and downward links.
func Matrix(set *Set) []Row {
	ch := set.Children()
	var rows []Row
	for _, r := range set.All() {
		rows = append(rows, Row{ID: r.ID, Level: Levels[r.Level].Prefix, Text: shorten(r.Text, 90), TracesUp: r.Trace, CoveredBy: ch[r.ID]})
	}
	return rows
}

// MatrixMarkdown renders the matrix as a table.
func MatrixMarkdown(rows []Row) string {
	var b strings.Builder
	b.WriteString("| ID | Text | Traces to | Covered by |\n|---|---|---|---|\n")
	for _, r := range rows {
		fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", r.ID, strings.ReplaceAll(r.Text, "|", "\\|"), strings.Join(r.TracesUp, ", "), strings.Join(r.CoveredBy, ", "))
	}
	return b.String()
}

// followsGWT tells whether the three parts appear in order (SwR-039).
func followsGWT(a string) bool {
	pos := 0
	for _, p := range gwt {
		loc := p.FindStringIndex(a[pos:])
		if loc == nil {
			return false
		}
		pos += loc[1]
	}
	return true
}

var refParts = []struct {
	name string
	re   *regexp.Regexp
}{
	{"How it works", regexp.MustCompile(`(?i)c[oó]mo funciona|how it works|comment [cç]a marche|wie es funktioniert`)},
	{"What is adapted", regexp.MustCompile(`(?i)qu[eé] se adapta|what is adapted|what we adapt|ce qui est adapt|was angepasst`)},
	{"What is discarded", regexp.MustCompile(`(?i)qu[eé] se descarta|what is discarded|what we discard|ce qui est [ée]cart|was verworfen`)},
}

// missingReferenceParts finds the section of a reference product and reports
// which of its three required sub-headings are absent (SwR-035).
func missingReferenceParts(d *Doc, ref string) []string {
	start := -1
	for i, h := range d.Headings {
		if strings.Contains(strings.ToLower(h.Text), strings.ToLower(ref)) {
			start = i
			break
		}
	}
	var missing []string
	if start < 0 {
		for _, p := range refParts {
			missing = append(missing, p.name)
		}
		return missing
	}
	var subs []string
	for _, h := range d.Headings[start+1:] {
		if h.Level <= d.Headings[start].Level {
			break
		}
		subs = append(subs, h.Text)
	}
	for _, p := range refParts {
		found := false
		for _, t := range subs {
			if p.re.MatchString(t) {
				found = true
			}
		}
		if !found {
			missing = append(missing, p.name)
		}
	}
	return missing
}
