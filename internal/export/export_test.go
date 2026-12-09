package export

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const doc = "# Candle shop\n\nSome **bold** and *italic* and `code`.\n\n## Needs\n\n- **StR-01** (Must) A customer pays.\n  - Trace: BR-01\n  - Acceptance:\n    - Given a cart, when paying, then an order exists.\n- Second item\n\n1. First\n2. Second\n\n| ID | Text |\n|---|---|\n| A | one |\n| B | two \\| three |\n\n```diagram\ntitle: Flow\na: Customer | pays\nb: Shop\na -> b: order\n```\n\n> quoted\n"

func wellFormed(t *testing.T, name string, b []byte) {
	t.Helper()
	d := xml.NewDecoder(bytes.NewReader(b))
	for {
		if _, err := d.Token(); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatalf("%s is not well-formed XML: %v", name, err)
		}
	}
}

func readZip(t *testing.T, path string) map[string][]byte {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	out := map[string][]byte{}
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		out[f.Name] = b
	}
	return out
}

func TestDOCXContainsDiagramAndIsWellFormed(t *testing.T) { // StR-14
	dir := t.TempDir()
	src := filepath.Join(dir, "StRS.md")
	os.WriteFile(src, []byte(doc), 0o644)
	r, err := Convert(src, filepath.Join(dir, "out"), "docx")
	if err != nil || r.Fallback {
		t.Fatalf("%v %+v", err, r)
	}
	files := readZip(t, r.Path)
	for n, b := range files {
		if strings.HasSuffix(n, ".xml") || strings.HasSuffix(n, ".rels") {
			wellFormed(t, n, b)
		}
	}
	var png string
	for n := range files {
		if strings.HasPrefix(n, "word/media/") {
			png = n
		}
	}
	if png == "" {
		t.Fatal("the diagram was not embedded")
	}
	if !strings.Contains(string(files["word/document.xml"]), "Candle shop") || !strings.Contains(string(files["word/document.xml"]), "<w:tbl>") {
		t.Error("headings or table missing")
	}
}

func TestODTMimetypeFirstAndWellFormed(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "SRS.md")
	os.WriteFile(src, []byte(doc), 0o644)
	r, err := Convert(src, filepath.Join(dir, "out"), "odt")
	if err != nil || r.Fallback {
		t.Fatalf("%v %+v", err, r)
	}
	zr, err := zip.OpenReader(r.Path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	if zr.File[0].Name != "mimetype" || zr.File[0].Method != zip.Store {
		t.Fatal("mimetype must be the first, uncompressed entry")
	}
	files := readZip(t, r.Path)
	for _, n := range []string{"content.xml", "styles.xml", "meta.xml", "META-INF/manifest.xml"} {
		wellFormed(t, n, files[n])
	}
	if _, ok := files["Pictures/diagram1.png"]; !ok {
		t.Fatal("diagram missing from ODT")
	}
}

func TestMarkdownExportRendersDiagramToImage(t *testing.T) { // StR-14 (chat), StR-19
	dir := t.TempDir()
	src := filepath.Join(dir, "BRS.md")
	os.WriteFile(src, []byte(doc), 0o644)
	r, err := Convert(src, filepath.Join(dir, "out"), "md")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(r.Path)
	if strings.Contains(string(b), "```diagram") || !strings.Contains(string(b), "BRS-diagram1.png") {
		t.Fatal("diagram block was not replaced by an image link")
	}
	if _, err := os.Stat(filepath.Join(dir, "out", "BRS-diagram1.png")); err != nil {
		t.Fatal(err)
	}
}

func TestFallbackToMarkdownKeepsContent(t *testing.T) { // StR-19
	dir := t.TempDir()
	src := filepath.Join(dir, "SyRS.md")
	os.WriteFile(src, []byte(doc), 0o644)
	out := filepath.Join(dir, "out")
	os.MkdirAll(out, 0o755)
	// a directory where the .docx must go makes the DOCX impossible
	os.MkdirAll(filepath.Join(out, "SyRS.docx"), 0o755)
	r, err := Convert(src, out, "docx")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Fallback || r.Format != "md" || len(r.Warnings) == 0 {
		t.Fatalf("expected a Markdown fallback with a warning, got %+v", r)
	}
	if _, err := os.Stat(filepath.Join(out, "SyRS.md")); err != nil {
		t.Fatal("fallback file missing")
	}
}

func TestWebImagesAreNeverDownloaded(t *testing.T) { // StR-15
	dir := t.TempDir()
	src := filepath.Join(dir, "x.md")
	os.WriteFile(src, []byte("# T\n\n![logo](https://example.com/a.png)\n"), 0o644)
	r, err := Convert(src, filepath.Join(dir, "o"), "docx")
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Warnings) == 0 {
		t.Fatal("expected a warning about the web image")
	}
}

func TestNestedListsInODT(t *testing.T) {
	var b strings.Builder
	writeList(&b, []Item{{Level: 0}, {Level: 1}, {Level: 1}, {Level: 0}})
	wellFormed(t, "list", []byte(`<r xmlns:text="x">`+b.String()+`</r>`))
}
