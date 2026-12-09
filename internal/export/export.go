package export

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // read user pictures
	"image/png"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"assistantengineer/internal/diagram"
)

// Result describes what Convert produced.
type Result struct {
	Path     string   `json:"path"`
	Format   string   `json:"format"`
	Fallback bool     `json:"fallback"`
	Warnings []string `json:"warnings,omitempty"`
}

// Formats supported by Convert.
var Formats = []string{"docx", "odt", "md"}

// Convert exports one Markdown document into outDir. When DOCX or ODT cannot
// be produced it writes Markdown instead and says so (StR-19); nothing the
// user answered is touched either way.
func Convert(srcPath, outDir, format string) (*Result, error) {
	format = strings.ToLower(format)
	ok := false
	for _, f := range Formats {
		ok = ok || f == format
	}
	if !ok {
		return nil, fmt.Errorf("format must be one of %v", Formats)
	}
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(filepath.Base(srcPath), filepath.Ext(srcPath))
	res := &Result{Format: format}
	warn := func(w string) { res.Warnings = append(res.Warnings, w) }
	blocks := ParseMarkdown(string(raw))
	title := base
	for _, b := range blocks {
		if b.Kind == "h" && b.Level == 1 {
			title = PlainText(b.Inlines)
			break
		}
	}
	resolve := imageResolver(filepath.Dir(srcPath), warn)

	if format != "md" {
		var data []byte
		var werr error
		func() {
			defer func() {
				if r := recover(); r != nil {
					werr = fmt.Errorf("export crashed: %v", r)
				}
			}()
			if format == "docx" {
				data, werr = WriteDOCX(title, blocks, resolve, warn)
			} else {
				data, werr = WriteODT(title, blocks, resolve, warn)
			}
		}()
		if werr == nil {
			out := filepath.Join(outDir, base+"."+format)
			if werr = writeFileAtomic(out, data); werr == nil {
				res.Path = out
				return res, nil
			}
		}
		warn(fmt.Sprintf("could not create %s (%v); Markdown was written instead and nothing was lost", strings.ToUpper(format), werr))
		res.Fallback, res.Format = true, "md"
	}
	out, err := writeMarkdown(srcPath, outDir, base, string(raw), warn)
	if err != nil {
		return nil, err
	}
	res.Path = out
	return res, nil
}

func writeFileAtomic(path string, data []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// imageResolver loads pictures and renders diagram blocks.
func imageResolver(dir string, warn func(string)) func(Block) (*Media, error) {
	n := 0
	return func(b Block) (*Media, error) {
		n++
		if b.Kind == "diagram" {
			r, err := diagram.Render(b.Src)
			if err != nil {
				return nil, fmt.Errorf("diagram %d could not be drawn: %v", n, err)
			}
			if r.Unsupported != "" {
				warn(fmt.Sprintf("diagram %d contains characters the built-in PNG font cannot draw (%s); they appear as '?' in DOCX/ODT. The SVG keeps them.", n, r.Unsupported))
			}
			cfg, _, err := image.DecodeConfig(bytes.NewReader(r.PNG))
			if err != nil {
				return nil, err
			}
			return &Media{Name: fmt.Sprintf("diagram%d.png", n), Data: r.PNG, W: cfg.Width, H: cfg.Height, DPI: 192, Alt: "diagram"}, nil
		}
		path := b.Src
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") {
			return nil, fmt.Errorf("image %q is a web address; the plugin never downloads anything", path)
		}
		if !filepath.IsAbs(path) {
			path = filepath.Join(dir, path)
		}
		if strings.HasSuffix(strings.ToLower(path), ".svg") { // use the PNG twin
			path = strings.TrimSuffix(path, filepath.Ext(path)) + ".png"
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("image %q was not found", b.Src)
		}
		cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || (format != "png" && format != "jpeg") {
			return nil, fmt.Errorf("image %q is not a PNG or JPEG", b.Src)
		}
		ext := ".png"
		if format == "jpeg" {
			ext = ".jpg"
		}
		sum := sha256.Sum256(data)
		dpi := 96
		if strings.Contains(filepath.Base(path), "diagram") || strings.HasPrefix(filepath.Base(path), "ae-") {
			dpi = 192 // pictures made by this plugin are drawn at 2x
		}
		return &Media{Name: "img-" + hex.EncodeToString(sum[:4]) + ext, Data: data, W: cfg.Width, H: cfg.Height, DPI: dpi, Alt: b.Alt}, nil
	}
}

var fenceDiagram = regexp.MustCompile("(?s)(```|~~~)diagram[^\n]*\n(.*?)\n(```|~~~)")

// writeMarkdown copies the document and replaces diagram blocks by images.
func writeMarkdown(srcPath, outDir, base, text string, warn func(string)) (string, error) {
	n := 0
	text = fenceDiagram.ReplaceAllStringFunc(text, func(block string) string {
		m := fenceDiagram.FindStringSubmatch(block)
		n++
		r, err := diagram.Render(m[2])
		if err != nil {
			warn(fmt.Sprintf("diagram %d could not be drawn: %v", n, err))
			return "> [diagram could not be drawn]"
		}
		name := fmt.Sprintf("%s-diagram%d.png", base, n)
		if werr := os.WriteFile(filepath.Join(outDir, name), r.PNG, 0o644); werr != nil {
			warn(werr.Error())
			return "> [diagram could not be saved]"
		}
		return fmt.Sprintf("![diagram %d](%s)", n, name)
	})
	// copy local pictures next to the document and keep relative links valid
	reImg := regexp.MustCompile(`!\[([^\]]*)\]\(([^)\s]+)\)`)
	text = reImg.ReplaceAllStringFunc(text, func(s string) string {
		m := reImg.FindStringSubmatch(s)
		src := m[2]
		if strings.Contains(src, "://") || filepath.IsAbs(src) {
			return s
		}
		data, err := os.ReadFile(filepath.Join(filepath.Dir(srcPath), src))
		if err != nil {
			warn(fmt.Sprintf("image %q was not found", src))
			return s
		}
		name := base + "-" + filepath.Base(src)
		if err := os.WriteFile(filepath.Join(outDir, name), data, 0o644); err != nil {
			warn(err.Error())
			return s
		}
		return fmt.Sprintf("![%s](%s)", m[1], name)
	})
	out := filepath.Join(outDir, base+".md")
	if err := writeFileAtomic(out, []byte(text)); err != nil {
		return "", err
	}
	if n == 0 && false {
		return "", errors.New("unreachable")
	}
	return out, nil
}

var _ = png.Encode
