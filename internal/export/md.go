// Package export turns the Markdown documents into DOCX, ODT or plain
// Markdown with their diagrams embedded. It reads a small, well-defined subset
// of Markdown and writes the file formats directly with the standard library.
package export

import (
	"regexp"
	"strings"
)

type Inline struct {
	Text   string
	Bold   bool
	Italic bool
	Code   bool
}

type Item struct {
	Level   int
	Ordered bool
	Inlines []Inline
}

type Block struct {
	Kind    string // h, p, list, table, img, diagram, code, quote
	Level   int
	Inlines []Inline
	Items   []Item
	Rows    [][][]Inline
	Src     string // image path or diagram source
	Alt     string
}

var (
	reHeading  = regexp.MustCompile(`^(#{1,6})\s+(.*?)\s*#*\s*$`)
	reBullet   = regexp.MustCompile(`^(\s*)([-*+])\s+(.*)$`)
	reOrdered  = regexp.MustCompile(`^(\s*)(\d+)[.)]\s+(.*)$`)
	reImage    = regexp.MustCompile(`^!\[([^\]]*)\]\(([^)\s]+)(?:\s+"[^"]*")?\)\s*$`)
	reTableSep = regexp.MustCompile(`^\s*\|?\s*:?-{2,}:?\s*(\|\s*:?-{2,}:?\s*)*\|?\s*$`)
	reFence    = regexp.MustCompile("^\\s*(```|~~~)\\s*([A-Za-z0-9_-]*)")
	reLink     = regexp.MustCompile(`\[([^\]]+)\]\(([^)\s]+)\)`)
	reComment  = regexp.MustCompile(`<!--.*?-->`)
)

// ParseMarkdown reads the supported subset.
func ParseMarkdown(src string) []Block {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = stripFrontmatter(src)
	lines := strings.Split(src, "\n")
	var out []Block
	var para []string
	flush := func() {
		if len(para) > 0 {
			out = append(out, Block{Kind: "p", Inlines: ParseInline(strings.Join(para, " "))})
			para = nil
		}
	}
	for i := 0; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		line = reComment.ReplaceAllString(line, "")
		if m := reFence.FindStringSubmatch(line); m != nil {
			flush()
			lang := strings.ToLower(m[2])
			var body []string
			for i++; i < len(lines) && !reFence.MatchString(lines[i]); i++ {
				body = append(body, lines[i])
			}
			if lang == "diagram" {
				out = append(out, Block{Kind: "diagram", Src: strings.Join(body, "\n")})
			} else {
				out = append(out, Block{Kind: "code", Src: strings.Join(body, "\n")})
			}
			continue
		}
		trim := strings.TrimSpace(line)
		switch {
		case trim == "":
			flush()
		case reHeading.MatchString(line):
			flush()
			m := reHeading.FindStringSubmatch(line)
			out = append(out, Block{Kind: "h", Level: len(m[1]), Inlines: ParseInline(m[2])})
		case reImage.MatchString(trim):
			flush()
			m := reImage.FindStringSubmatch(trim)
			out = append(out, Block{Kind: "img", Alt: m[1], Src: m[2]})
		case strings.HasPrefix(trim, "|") && i+1 < len(lines) && reTableSep.MatchString(strings.TrimSpace(lines[i+1])):
			flush()
			var rows [][][]Inline
			rows = append(rows, cells(trim))
			i++ // separator
			for i+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i+1]), "|") {
				i++
				rows = append(rows, cells(strings.TrimSpace(lines[i])))
			}
			out = append(out, Block{Kind: "table", Rows: rows})
		case reBullet.MatchString(line) || reOrdered.MatchString(line):
			flush()
			var items []Item
			j := i
			for ; j < len(lines); j++ {
				l := strings.TrimRight(lines[j], " \t")
				if m := reBullet.FindStringSubmatch(l); m != nil {
					items = append(items, Item{Level: indentLevel(m[1]), Inlines: ParseInline(m[3])})
				} else if m := reOrdered.FindStringSubmatch(l); m != nil {
					items = append(items, Item{Level: indentLevel(m[1]), Ordered: true, Inlines: ParseInline(m[3])})
				} else if strings.TrimSpace(l) != "" && len(items) > 0 && strings.HasPrefix(l, "  ") && !strings.HasPrefix(strings.TrimSpace(l), "|") {
					last := &items[len(items)-1] // wrapped continuation
					last.Inlines = append(last.Inlines, ParseInline(" "+strings.TrimSpace(l))...)
				} else if strings.TrimSpace(l) == "" && j+1 < len(lines) && (reBullet.MatchString(lines[j+1]) || reOrdered.MatchString(lines[j+1])) {
					continue
				} else {
					break
				}
			}
			i = j - 1
			out = append(out, Block{Kind: "list", Items: items})
		case strings.HasPrefix(trim, ">"):
			flush()
			var q []string
			for ; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), ">"); i++ {
				q = append(q, strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(lines[i]), ">")))
			}
			i--
			out = append(out, Block{Kind: "quote", Inlines: ParseInline(strings.Join(q, " "))})
		case trim == "---" || trim == "***" || trim == "___":
			flush()
		default:
			para = append(para, trim)
		}
	}
	flush()
	return out
}

func stripFrontmatter(s string) string {
	if strings.HasPrefix(s, "---\n") {
		if end := strings.Index(s[4:], "\n---\n"); end >= 0 {
			return s[4+end+5:]
		}
	}
	return s
}

func indentLevel(ws string) int {
	n := len(strings.ReplaceAll(ws, "\t", "    "))
	lvl := n / 2
	if lvl > 3 {
		lvl = 3
	}
	return lvl
}

func cells(line string) [][]Inline {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	var parts []string
	cur := ""
	for i := 0; i < len(line); i++ {
		if line[i] == '\\' && i+1 < len(line) && line[i+1] == '|' {
			cur += "|"
			i++
			continue
		}
		if line[i] == '|' {
			parts = append(parts, cur)
			cur = ""
			continue
		}
		cur += string(line[i])
	}
	parts = append(parts, cur)
	var out [][]Inline
	for _, p := range parts {
		out = append(out, ParseInline(strings.TrimSpace(p)))
	}
	return out
}

// ParseInline handles **bold**, *italic*, `code` and [text](url).
func ParseInline(s string) []Inline {
	s = reLink.ReplaceAllString(s, "$1 ($2)")
	var out []Inline
	var buf strings.Builder
	bold, italic := false, false
	emit := func() {
		if buf.Len() > 0 {
			out = append(out, Inline{Text: buf.String(), Bold: bold, Italic: italic})
			buf.Reset()
		}
	}
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		switch {
		case r[i] == '\\' && i+1 < len(r):
			buf.WriteRune(r[i+1])
			i++
		case r[i] == '`':
			j := i + 1
			for j < len(r) && r[j] != '`' {
				j++
			}
			if j < len(r) {
				emit()
				out = append(out, Inline{Text: string(r[i+1 : j]), Code: true})
				i = j
			} else {
				buf.WriteRune(r[i])
			}
		case r[i] == '*' && i+1 < len(r) && r[i+1] == '*':
			emit()
			bold = !bold
			i++
		case r[i] == '*' || (r[i] == '_' && (i == 0 || r[i-1] == ' ') && i+1 < len(r) && r[i+1] != ' '):
			emit()
			italic = !italic
		case r[i] == '_' && italic && (i+1 == len(r) || r[i+1] == ' ' || r[i+1] == '.' || r[i+1] == ','):
			emit()
			italic = false
		default:
			buf.WriteRune(r[i])
		}
	}
	emit()
	return out
}

// PlainText flattens inlines.
func PlainText(in []Inline) string {
	var b strings.Builder
	for _, i := range in {
		b.WriteString(i.Text)
	}
	return b.String()
}
