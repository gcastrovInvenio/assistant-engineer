package state

import (
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

var accents = map[rune]string{
	'á': "a", 'à': "a", 'ä': "a", 'â': "a", 'ã': "a", 'å': "a",
	'é': "e", 'è': "e", 'ë': "e", 'ê': "e",
	'í': "i", 'ì': "i", 'ï': "i", 'î': "i",
	'ó': "o", 'ò': "o", 'ö': "o", 'ô': "o", 'õ': "o",
	'ú': "u", 'ù': "u", 'ü': "u", 'û': "u",
	'ñ': "n", 'ç': "c",
}

// FolderName turns a project name into the name of its folder: snake_case,
// lower case, no accents, at most 50 characters, "project" when nothing is left.
func FolderName(name string) string {
	var b strings.Builder
	lastUnderscore := true // also trims leading separators
	for _, r := range strings.ToLower(name) {
		if rep, ok := accents[r]; ok {
			b.WriteString(rep)
			lastUnderscore = false
			continue
		}
		if r < unicode.MaxASCII && (r >= 'a' && r <= 'z' || r >= '0' && r <= '9') {
			b.WriteRune(r)
			lastUnderscore = false
			continue
		}
		if !lastUnderscore {
			b.WriteByte('_')
			lastUnderscore = true
		}
	}
	out := strings.Trim(b.String(), "_")
	if len(out) > 50 {
		out = strings.Trim(out[:50], "_")
	}
	if out == "" {
		return "project"
	}
	return out
}

// ProjectInfo describes a project found on disk.
type ProjectInfo struct {
	Dir   string `json:"dir"`
	Name  string `json:"name"`
	Phase string `json:"phase"`
}

// FindProjects looks for projects in dir itself and in its immediate subfolders.
func FindProjects(dir string) []ProjectInfo {
	var out []ProjectInfo
	add := func(d string) {
		if s, err := Load(d); err == nil {
			out = append(out, ProjectInfo{Dir: d, Name: s.Project, Phase: s.Phase})
		}
	}
	add(dir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return out
	}
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			add(filepath.Join(dir, e.Name()))
		}
	}
	return out
}
