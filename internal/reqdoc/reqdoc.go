// Package reqdoc reads requirement documents written in Markdown, checks the
// mechanical part of their quality and builds the traceability chain.
//
// A requirement is a bullet that starts with a bold identifier:
//
//   - **SwR-012** (Must) The text of the requirement.
//   - Trace: SyR-003, SyR-004
//   - Acceptance:
//   - Given ..., when ..., then ...
//
// The labels "Trace:" and "Acceptance:" are machine keys and stay in English
// in every language; the rest of the text is written in the user's language.
// The StRS style "- **StR-03 (Must):** text" is read as well.
package reqdoc

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Levels, from business need down to software.
var Levels = []struct{ Prefix, Phase string }{
	{"BR", "brs"}, {"StR", "strs"}, {"SyR", "syrs"}, {"SwR", "srs"},
}

// FileFor is the document file of a phase, relative to the project.
func FileFor(phase string) string {
	names := map[string]string{"brs": "BRS.md", "strs": "StRS.md", "syrs": "SyRS.md", "srs": "SRS.md"}
	return filepath.Join("requirements", names[phase])
}

type Req struct {
	ID         string   `json:"id"`
	Level      int      `json:"level"`
	Priority   string   `json:"priority,omitempty"`
	Text       string   `json:"text"`
	Trace      []string `json:"trace,omitempty"`
	Acceptance []string `json:"acceptance,omitempty"`
	References []string `json:"references,omitempty"` // "Reference: X" lines (SwR-035)
	File       string   `json:"file"`
	Line       int      `json:"line"`
}

type Issue struct {
	Severity string `json:"severity"` // error | warning
	Code     string `json:"code"`
	ID       string `json:"id,omitempty"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Message  string `json:"message"`
}

// Heading is a Markdown heading, kept to check reference sections.
type Heading struct {
	Level int
	Text  string
	Line  int
}

type Doc struct {
	Phase    string
	File     string
	Headings []Heading
	Reqs     []Req
	Issues   []Issue // problems found while reading (pending markers, template fields)
}

var (
	idPat   = `([A-Za-z]{1,4}-\d{1,4})`
	reqLine = regexp.MustCompile(`^(\s*)[-*]\s+\*\*` + idPat + `(?:\s*\(([^)]*)\))?\s*:?\*\*\s*(?:\(([^)]*)\))?\s*:?\s*(.*)$`)
	traceKV = regexp.MustCompile(`^\s*[-*]\s+Trace:\s*(.*)$`)
	refKV   = regexp.MustCompile(`^\s*[-*]\s+Reference:\s*(.*)$`)
	heading = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	acceKV  = regexp.MustCompile(`^(\s*)[-*]\s+Acceptance:\s*(.*)$`)
	idFind  = regexp.MustCompile(`[A-Za-z]{1,4}-\d{1,4}`)
	bullet  = regexp.MustCompile(`^(\s*)[-*]\s+(.*)$`)
	fence   = regexp.MustCompile("^\\s*(```|~~~)")
)

// LevelOf returns the level of an identifier, or -1.
func LevelOf(id string) int {
	for i, l := range Levels {
		if strings.HasPrefix(id, l.Prefix+"-") {
			return i
		}
	}
	return -1
}

// pendingWords are expressions that mean "to be decided later" (several
// languages). A document that contains one cannot leave its phase.
var pendingWords = []*regexp.Regexp{
	regexp.MustCompile(`\b(TBD|TBC|TODO|FIXME)\b`), // upper case only: "todo" is an ordinary Spanish word
	regexp.MustCompile(`(?i)to be (defined|determined|decided|resolved|confirmed)`),
	regexp.MustCompile(`(?i)por (definir|resolver|determinar|decidir|confirmar)`),
	regexp.MustCompile(`(?i)pendiente de (definir|definici[oó]n|resolver|decidir)`),
	regexp.MustCompile(`(?i)(a|à) (définir|determiner|préciser)`),
	regexp.MustCompile(`(?i)\ba (definir|resolver|determinar|decidir)\b`),
	regexp.MustCompile(`(?i)noch (festzulegen|zu klären|offen)`),
	regexp.MustCompile(`(?i)\b(por aprobar|pendiente de aprobaci[oó]n|to be approved|awaiting approval|pending approval|en attente d'approbation)\b`), // approval lives in the chat, never in the document
	regexp.MustCompile(`\?\?\?`),
	regexp.MustCompile(`\[\s*\?\s*\]`),
}

var templateField = regexp.MustCompile(`\{\{[^}]*\}\}`)

var inlineCode = regexp.MustCompile("`[^`]*`")

// quoted text is a mention of a marker, not a marker ("por definir" as an example)
var quotedText = regexp.MustCompile(`"[^"\n]*"|“[^”\n]*”|«[^»\n]*»`)

// PendingMarkers returns the pending expressions found in a line. Text inside
// `code spans` is ignored so a document may quote a marker as an example.
func PendingMarkers(line string, extra []string) []string {
	line = inlineCode.ReplaceAllString(line, "")
	line = quotedText.ReplaceAllString(line, "")
	var out []string
	for _, p := range pendingWords {
		if m := p.FindString(line); m != "" {
			out = append(out, m)
		}
	}
	low := strings.ToLower(line)
	for _, e := range extra {
		if e != "" && strings.Contains(low, strings.ToLower(e)) {
			out = append(out, e)
		}
	}
	return out
}

// ParseFile reads one document.
func ParseFile(path, phase string, extraPending []string) (*Doc, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Parse(f, path, phase, extraPending)
}

type reader interface{ Read([]byte) (int, error) }

func Parse(r reader, file, phase string, extraPending []string) (*Doc, error) {
	d := &Doc{Phase: phase, File: file}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var cur *Req
	curIndent := 0
	inAcc, accIndent := false, 0
	inFence := false
	n := 0
	flush := func() {
		if cur != nil {
			d.Reqs = append(d.Reqs, *cur)
			cur = nil
		}
		inAcc = false
	}
	for sc.Scan() {
		n++
		line := sc.Text()
		if fence.MatchString(line) {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if m := heading.FindStringSubmatch(line); m != nil {
			d.Headings = append(d.Headings, Heading{Level: len(m[1]), Text: m[2], Line: n})
		}
		for _, m := range PendingMarkers(line, extraPending) {
			d.Issues = append(d.Issues, Issue{Severity: "error", Code: "pending-marker", File: file, Line: n,
				Message: fmt.Sprintf("pending marker %q: a document with pending markers cannot leave its phase", m)})
		}
		if m := templateField.FindString(line); m != "" {
			d.Issues = append(d.Issues, Issue{Severity: "error", Code: "unfilled-template-field", File: file, Line: n,
				Message: fmt.Sprintf("template field %s was never filled in", m)})
		}
		if m := reqLine.FindStringSubmatch(line); m != nil {
			flush()
			if LevelOf(m[2]) < 0 { // R-01, C-01, A-01, D-01...: constraints and notes are not traced requirements
				continue
			}
			prio := m[3]
			if prio == "" {
				prio = m[4]
			}
			cur = &Req{ID: m[2], Level: LevelOf(m[2]), Priority: strings.TrimSpace(prio), Text: strings.TrimSpace(m[5]), File: file, Line: n}
			curIndent = len(m[1])
			continue
		}
		if cur == nil {
			continue
		}
		if strings.TrimSpace(line) == "" {
			continue
		}
		ind := len(line) - len(strings.TrimLeft(line, " \t"))
		if ind <= curIndent {
			flush()
			continue
		}
		if m := traceKV.FindStringSubmatch(line); m != nil {
			cur.Trace = append(cur.Trace, idFind.FindAllString(m[1], -1)...)
			inAcc = false
			continue
		}
		if m := refKV.FindStringSubmatch(line); m != nil {
			for _, r := range strings.Split(m[1], ",") {
				if r = strings.TrimSpace(r); r != "" {
					cur.References = append(cur.References, r)
				}
			}
			inAcc = false
			continue
		}
		if m := acceKV.FindStringSubmatch(line); m != nil {
			inAcc, accIndent = true, len(m[1])
			if t := strings.TrimSpace(m[2]); t != "" {
				cur.Acceptance = append(cur.Acceptance, t)
			}
			continue
		}
		if inAcc {
			if m := bullet.FindStringSubmatch(line); m != nil && len(m[1]) > accIndent {
				cur.Acceptance = append(cur.Acceptance, strings.TrimSpace(m[2]))
				continue
			}
			if ind > accIndent { // wrapped continuation of the last item
				if k := len(cur.Acceptance); k > 0 {
					cur.Acceptance[k-1] += " " + strings.TrimSpace(line)
				}
				continue
			}
			inAcc = false
		}
		cur.Text += " " + strings.TrimSpace(line) // wrapped continuation of the text
	}
	flush()
	return d, sc.Err()
}

// ---- project-wide set ----

type Set struct {
	Docs map[string]*Doc // by phase
}

// Load reads every existing requirement document of the project.
func Load(project string, extraPending []string) (*Set, error) {
	s := &Set{Docs: map[string]*Doc{}}
	for _, l := range Levels {
		p := filepath.Join(project, FileFor(l.Phase))
		if _, err := os.Stat(p); err != nil {
			continue
		}
		d, err := ParseFile(p, l.Phase, extraPending)
		if err != nil {
			return nil, err
		}
		d.File = FileFor(l.Phase)
		for i := range d.Reqs {
			d.Reqs[i].File = d.File
		}
		for i := range d.Issues {
			d.Issues[i].File = d.File
		}
		s.Docs[l.Phase] = d
	}
	return s, nil
}

func (s *Set) All() []Req {
	var out []Req
	for _, l := range Levels {
		if d := s.Docs[l.Phase]; d != nil {
			out = append(out, d.Reqs...)
		}
	}
	return out
}

func (s *Set) ByID() map[string]Req {
	m := map[string]Req{}
	for _, r := range s.All() {
		if _, dup := m[r.ID]; !dup {
			m[r.ID] = r
		}
	}
	return m
}

// Children maps a requirement to the requirements that trace to it.
func (s *Set) Children() map[string][]string {
	c := map[string][]string{}
	for _, r := range s.All() {
		for _, t := range r.Trace {
			c[t] = append(c[t], r.ID)
		}
	}
	for k := range c {
		sort.Strings(c[k])
	}
	return c
}

// Descendants returns every requirement below id, in order of discovery.
func (s *Set) Descendants(id string) []string {
	ch := s.Children()
	seen := map[string]bool{id: true}
	var out []string
	var walk func(string)
	walk = func(x string) {
		for _, c := range ch[x] {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
				walk(c)
			}
		}
	}
	walk(id)
	sort.Strings(out)
	return out
}

// Ancestors returns every requirement above id.
func (s *Set) Ancestors(id string) []string {
	by := s.ByID()
	seen := map[string]bool{id: true}
	var out []string
	var walk func(string)
	walk = func(x string) {
		for _, t := range by[x].Trace {
			if !seen[t] {
				seen[t] = true
				out = append(out, t)
				walk(t)
			}
		}
	}
	walk(id)
	sort.Strings(out)
	return out
}

// safe returns the requirements of a possibly missing document.
func (d *Doc) Safe() []Req {
	if d == nil {
		return nil
	}
	return d.Reqs
}
