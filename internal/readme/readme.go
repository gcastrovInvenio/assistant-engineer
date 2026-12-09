// Package readme writes the default README.md of the user's project from the
// approved requirements. It invents nothing: every sentence comes from a
// requirement, a passing test or something the user or the agent supplied.
package readme

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

// Input is everything the README may say.
type Input struct {
	Name     string   // project name as stored
	Language string   // language code chosen by the user
	Purpose  string   // text of the first business requirement
	Needs    []string // texts of the first stakeholder requirements
	Works    []string // names of the tests that pass
	Run      string   // how to run it, only if the agent verified it
	License  string   // empty: a placeholder the user must confirm
	Files    []string // project files that exist and may be linked
}

// Title turns a code name into the words a person would say:
// "neurodivergent-ultimate_agent" -> "Neurodivergent Ultimate Agent".
func Title(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	var prev rune
	for _, r := range name {
		switch {
		case r == '-' || r == '_' || r == '.':
			b.WriteRune(' ')
			prev = ' '
			continue
		case unicode.IsUpper(r) && unicode.IsLower(prev):
			b.WriteRune(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	words := strings.Fields(b.String())
	if name == strings.ToLower(name) { // a slug in lower case: capitalise each word
		for i, w := range words {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

type labels struct{ problem, works, run, runNone, reqs, status, licence, licenceNone string }

var text = map[string]labels{
	"en": {"The problem and who it is for", "What works", "How to run it", "The way to run it has not been confirmed yet. The owner must write it here.", "Requirements", "The approved requirements are in the `requirements/` folder.", "Licence", "The owner must confirm the licence."},
	"es": {"El problema y para quién es", "Qué funciona", "Cómo ejecutarlo", "Todavía no se ha confirmado cómo ejecutarlo. La persona responsable debe escribirlo aquí.", "Requisitos", "Los requisitos aprobados están en la carpeta `requirements/`.", "Licencia", "La persona responsable debe confirmar la licencia."},
}

var trailing = regexp.MustCompile(`[\s.]+$`)

// Build returns the README text.
func Build(in Input) string {
	l, ok := text[in.Language]
	if !ok {
		l = text["en"]
	}
	exists := map[string]bool{}
	for _, f := range in.Files {
		exists[f] = true
	}
	var b strings.Builder
	title := Title(in.Name)
	if title == "" {
		title = "Project"
	}
	fmt.Fprintf(&b, "<h1 align=\"center\">%s</h1>\n\n", title)
	if in.Purpose != "" {
		fmt.Fprintf(&b, "<p align=\"center\">%s.</p>\n\n", trailing.ReplaceAllString(in.Purpose, ""))
	}
	if len(in.Needs) > 0 {
		fmt.Fprintf(&b, "## %s\n\n", l.problem)
		for _, n := range in.Needs {
			fmt.Fprintf(&b, "- %s\n", n)
		}
		b.WriteString("\n")
	}
	if len(in.Works) > 0 {
		fmt.Fprintf(&b, "## %s\n\n", l.works)
		for _, w := range in.Works {
			fmt.Fprintf(&b, "- %s\n", w)
		}
		b.WriteString("\n")
	}
	fmt.Fprintf(&b, "## %s\n\n", l.run)
	if in.Run != "" {
		b.WriteString(strings.TrimSpace(in.Run) + "\n\n")
	} else {
		b.WriteString(l.runNone + "\n\n")
	}
	fmt.Fprintf(&b, "## %s\n\n%s\n", l.reqs, l.status)
	for _, f := range []string{"requirements/BRS.md", "requirements/StRS.md", "requirements/SyRS.md", "requirements/SRS.md"} {
		if exists[f] { // only files that exist
			fmt.Fprintf(&b, "- [%s](%s)\n", strings.TrimSuffix(strings.TrimPrefix(f, "requirements/"), ".md"), f)
		}
	}
	fmt.Fprintf(&b, "\n## %s\n\n", l.licence)
	if in.License != "" {
		b.WriteString(in.License + "\n")
	} else {
		b.WriteString(l.licenceNone + "\n")
	}
	return b.String()
}
