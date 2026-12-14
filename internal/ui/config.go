package ui

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"assistantengineer/internal/form"
	"assistantengineer/internal/state"
)

// Config is .assistantengineer/config.json: what the user chose for the page
// and the page texts the agent translated once for this project.
type Config struct {
	Theme string            `json:"theme,omitempty"` // light | dark
	Texts map[string]string `json:"texts,omitempty"`
}

func ConfigPath(project string) string { return filepath.Join(project, state.Dir, "config.json") }

// LoadConfig never fails: a missing or damaged file means the defaults.
func LoadConfig(project string) Config {
	var c Config
	if b, err := os.ReadFile(ConfigPath(project)); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return c
}

func (c Config) save(project string) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	return writeAtomic(ConfigPath(project), append(b, '\n'), 0o644)
}

// SetTheme saves the theme the user picked on the page.
func SetTheme(project, theme string) error {
	if theme != "light" && theme != "dark" {
		return errors.New("theme must be light or dark")
	}
	c := LoadConfig(project)
	c.Theme = theme
	return c.save(project)
}

// Texts is the catalogue the page uses for this project.
func Texts(project string) form.Texts {
	return form.DefaultTexts().Merge(LoadConfig(project).Texts)
}

const maxText = 300

var marker = regexp.MustCompile(`\{[a-zA-Z]+\}`)

// SetTexts validates a translation of the catalogue and saves it. Unknown keys,
// long texts and texts that lose a {marker} are refused, so the page cannot be
// broken (or made to say something else) by a bad translation.
func SetTexts(project string, in map[string]string) error {
	def := form.DefaultTexts()
	for k, v := range in {
		d, ok := def[k]
		if !ok {
			return errors.New("unknown text key: " + k)
		}
		if strings.TrimSpace(v) == "" || len([]rune(v)) > maxText {
			return errors.New("text " + k + " must have 1 to 300 characters")
		}
		for _, m := range marker.FindAllString(d, -1) {
			if !strings.Contains(v, m) {
				return errors.New("text " + k + " must keep the marker " + m)
			}
		}
		if len(marker.FindAllString(v, -1)) != len(marker.FindAllString(d, -1)) {
			return errors.New("text " + k + " has a marker the original does not have")
		}
	}
	c := LoadConfig(project)
	if c.Texts == nil {
		c.Texts = map[string]string{}
	}
	for k, v := range in {
		c.Texts[k] = v
	}
	return c.save(project)
}

func writeAtomic(path string, b []byte, mode os.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(name)
		return err
	}
	return os.Rename(name, path)
}
