package export

import (
	"archive/zip"
	"bytes"
	"fmt"
	"strings"
)

const nsODT = `xmlns:office="urn:oasis:names:tc:opendocument:xmlns:office:1.0"
	xmlns:style="urn:oasis:names:tc:opendocument:xmlns:style:1.0"
	xmlns:text="urn:oasis:names:tc:opendocument:xmlns:text:1.0"
	xmlns:table="urn:oasis:names:tc:opendocument:xmlns:table:1.0"
	xmlns:draw="urn:oasis:names:tc:opendocument:xmlns:drawing:1.0"
	xmlns:fo="urn:oasis:names:tc:opendocument:xmlns:xsl-fo-compatible:1.0"
	xmlns:xlink="http://www.w3.org/1999/xlink"
	xmlns:svg="urn:oasis:names:tc:opendocument:xmlns:svg-compatible:1.0"
	xmlns:dc="http://purl.org/dc/elements/1.1/"
	xmlns:meta="urn:oasis:names:tc:opendocument:xmlns:meta:1.0"`

func odtSpans(in []Inline) string {
	var b strings.Builder
	for _, i := range in {
		if i.Text == "" {
			continue
		}
		style := ""
		switch {
		case i.Code:
			style = "Tcode"
		case i.Bold && i.Italic:
			style = "Tbi"
		case i.Bold:
			style = "Tb"
		case i.Italic:
			style = "Ti"
		}
		t := esc(i.Text)
		if style == "" {
			b.WriteString(t)
		} else {
			fmt.Fprintf(&b, `<text:span text:style-name="%s">%s</text:span>`, style, t)
		}
	}
	return b.String()
}

// WriteODT builds an OpenDocument text file.
func WriteODT(title string, blocks []Block, res func(Block) (*Media, error), warn func(string)) ([]byte, error) {
	var body strings.Builder
	var media []Media
	for _, bl := range blocks {
		switch bl.Kind {
		case "h":
			lvl := bl.Level
			if lvl > 4 {
				lvl = 4
			}
			fmt.Fprintf(&body, `<text:h text:style-name="Heading_20_%d" text:outline-level="%d">%s</text:h>`, lvl, lvl, odtSpans(bl.Inlines))
		case "p":
			fmt.Fprintf(&body, `<text:p text:style-name="Text_20_body">%s</text:p>`, odtSpans(bl.Inlines))
		case "quote":
			fmt.Fprintf(&body, `<text:p text:style-name="Quotations">%s</text:p>`, odtSpans(bl.Inlines))
		case "code":
			for _, ln := range strings.Split(bl.Src, "\n") {
				fmt.Fprintf(&body, `<text:p text:style-name="Preformatted_20_Text">%s</text:p>`, esc(ln))
			}
		case "list":
			writeList(&body, bl.Items)
		case "table":
			cols := 0
			for _, r := range bl.Rows {
				if len(r) > cols {
					cols = len(r)
				}
			}
			if cols == 0 {
				continue
			}
			fmt.Fprintf(&body, `<table:table table:name="Table%d" table:style-name="Tbl"><table:table-column table:style-name="Col" table:number-columns-repeated="%d"/>`, len(media)+body.Len(), cols)
			for ri, r := range bl.Rows {
				body.WriteString(`<table:table-row>`)
				for c := 0; c < cols; c++ {
					var cell []Inline
					if c < len(r) {
						cell = r[c]
					}
					st, ps := "Cell", "Text_20_body"
					if ri == 0 {
						st, ps = "CellHead", "TableHeading"
					}
					fmt.Fprintf(&body, `<table:table-cell table:style-name="%s" office:value-type="string"><text:p text:style-name="%s">%s</text:p></table:table-cell>`, st, ps, odtSpans(cell))
				}
				body.WriteString(`</table:table-row>`)
			}
			body.WriteString(`</table:table>`)
		case "img", "diagram":
			m, err := res(bl)
			if err != nil {
				warn(err.Error())
				fmt.Fprintf(&body, `<text:p text:style-name="Text_20_body"><text:span text:style-name="Ti">%s</text:span></text:p>`, esc("["+err.Error()+"]"))
				continue
			}
			media = append(media, *m)
			dpi := float64(m.DPI)
			if dpi == 0 {
				dpi = 96
			}
			wcm, hcm := float64(m.W)/dpi*2.54, float64(m.H)/dpi*2.54
			if wcm > 16 {
				hcm, wcm = hcm*16/wcm, 16
			}
			fmt.Fprintf(&body, `<text:p text:style-name="Centered"><draw:frame draw:style-name="Fr" draw:name="Image%d" text:anchor-type="as-char" svg:width="%.2fcm" svg:height="%.2fcm"><draw:image xlink:href="Pictures/%s" xlink:type="simple" xlink:show="embed" xlink:actuate="onLoad"/><svg:desc>%s</svg:desc></draw:frame></text:p>`,
				len(media), wcm, hcm, esc(m.Name), esc(m.Alt))
			if m.Alt != "" && m.Alt != "diagram" {
				fmt.Fprintf(&body, `<text:p text:style-name="CaptionP">%s</text:p>`, esc(m.Alt))
			}
		}
	}
	content := `<?xml version="1.0" encoding="UTF-8"?><office:document-content ` + nsODT + ` office:version="1.2"><office:automatic-styles>` + odtAuto + `</office:automatic-styles><office:body><office:text>` + body.String() + `</office:text></office:body></office:document-content>`
	styles := `<?xml version="1.0" encoding="UTF-8"?><office:document-styles ` + nsODT + ` office:version="1.2"><office:styles>` + odtStyles + `</office:styles></office:document-styles>`
	meta := `<?xml version="1.0" encoding="UTF-8"?><office:document-meta ` + nsODT + ` office:version="1.2"><office:meta><dc:title>` + esc(title) + `</dc:title><meta:generator>assistantengineer</meta:generator></office:meta></office:document-meta>`
	var man strings.Builder
	man.WriteString(`<?xml version="1.0" encoding="UTF-8"?><manifest:manifest xmlns:manifest="urn:oasis:names:tc:opendocument:xmlns:manifest:1.0" manifest:version="1.2"><manifest:file-entry manifest:full-path="/" manifest:version="1.2" manifest:media-type="application/vnd.oasis.opendocument.text"/><manifest:file-entry manifest:full-path="content.xml" manifest:media-type="text/xml"/>
<manifest:file-entry manifest:full-path="styles.xml" manifest:media-type="text/xml"/><manifest:file-entry manifest:full-path="meta.xml" manifest:media-type="text/xml"/>`)
	for _, m := range media {
		typ := "image/png"
		if strings.HasSuffix(m.Name, ".jpg") || strings.HasSuffix(m.Name, ".jpeg") {
			typ = "image/jpeg"
		}
		fmt.Fprintf(&man, `<manifest:file-entry manifest:full-path="Pictures/%s" manifest:media-type="%s"/>`, esc(m.Name), typ)
	}
	man.WriteString(`</manifest:manifest>`)

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	// the mimetype entry must come first and must not be compressed
	w, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		return nil, err
	}
	if _, err := w.Write([]byte("application/vnd.oasis.opendocument.text")); err != nil {
		return nil, err
	}
	for _, f := range []struct{ n, c string }{{"content.xml", content}, {"styles.xml", styles}, {"meta.xml", meta}, {"META-INF/manifest.xml", man.String()}} {
		w, err := zw.Create(f.n)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.c)); err != nil {
			return nil, err
		}
	}
	for _, m := range media {
		w, err := zw.Create("Pictures/" + m.Name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write(m.Data); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func writeList(b *strings.Builder, items []Item) {
	style := "Lbullet"
	if len(items) > 0 && items[0].Ordered {
		style = "Lnumber"
	}
	open := func() { fmt.Fprintf(b, `<text:list text:style-name="%s">`, style) }
	depth := -1
	for _, it := range items {
		lvl := min(it.Level, depth+1)
		switch {
		case depth == -1:
			open()
			depth = 0
		case lvl > depth: // nested list lives inside the item that is still open
			open()
			depth++
		default:
			for depth > lvl {
				b.WriteString(`</text:list-item></text:list>`)
				depth--
			}
			b.WriteString(`</text:list-item>`)
		}
		fmt.Fprintf(b, `<text:list-item><text:p text:style-name="List_20_Contents">%s</text:p>`, odtSpans(it.Inlines))
	}
	if depth >= 0 {
		b.WriteString(`</text:list-item>`)
		for ; depth > 0; depth-- {
			b.WriteString(`</text:list></text:list-item>`)
		}
		b.WriteString(`</text:list>`)
	}
}

var odtAuto = `<style:style style:name="Tb" style:family="text"><style:text-properties fo:font-weight="bold"/></style:style>` +
	`<style:style style:name="Ti" style:family="text"><style:text-properties fo:font-style="italic"/></style:style>` +
	`<style:style style:name="Tbi" style:family="text"><style:text-properties fo:font-weight="bold" fo:font-style="italic"/></style:style>` +
	`<style:style style:name="Tcode" style:family="text"><style:text-properties style:font-name="Liberation Mono" fo:font-family="'Liberation Mono', monospace" fo:background-color="#f0f0f0"/></style:style>` +
	`<style:style style:name="Centered" style:family="paragraph"><style:paragraph-properties fo:text-align="center"/></style:style>` +
	`<style:style style:name="CaptionP" style:family="paragraph"><style:paragraph-properties fo:text-align="center"/><style:text-properties fo:font-style="italic" fo:font-size="9pt" fo:color="#555b66"/></style:style>` +
	`<style:style style:name="Fr" style:family="graphic"><style:graphic-properties style:wrap="none" style:vertical-pos="top" style:vertical-rel="baseline"/></style:style>` +
	`<style:style style:name="Tbl" style:family="table"><style:table-properties style:width="17cm" table:align="left"/></style:style>` +
	`<style:style style:name="Col" style:family="table-column"/>` +
	`<style:style style:name="Cell" style:family="table-cell"><style:table-cell-properties fo:padding="0.1cm" fo:border="0.5pt solid #9aa3b5"/></style:style>` +
	`<style:style style:name="CellHead" style:family="table-cell"><style:table-cell-properties fo:padding="0.1cm" fo:border="0.5pt solid #9aa3b5" fo:background-color="#e7ecfb"/></style:style>` +
	`<text:list-style style:name="Lbullet">` + bulletLevels + `</text:list-style>` +
	`<text:list-style style:name="Lnumber">` + numberLevels + `</text:list-style>`

var bulletLevels = func() string {
	var b strings.Builder
	for l := 1; l <= 4; l++ {
		fmt.Fprintf(&b, `<text:list-level-style-bullet text:level="%d" text:bullet-char="•"><style:list-level-properties text:list-level-position-and-space-mode="label-alignment"><style:list-level-label-alignment text:label-followed-by="listtab" text:list-tab-stop-position="%.2fcm" fo:text-indent="-0.5cm" fo:margin-left="%.2fcm"/></style:list-level-properties></text:list-level-style-bullet>`, l, 0.5+0.8*float64(l), 0.5+0.8*float64(l))
	}
	return b.String()
}()

var numberLevels = func() string {
	var b strings.Builder
	for l := 1; l <= 4; l++ {
		fmt.Fprintf(&b, `<text:list-level-style-number text:level="%d" style:num-suffix="." style:num-format="1"><style:list-level-properties text:list-level-position-and-space-mode="label-alignment"><style:list-level-label-alignment text:label-followed-by="listtab" text:list-tab-stop-position="%.2fcm" fo:text-indent="-0.6cm" fo:margin-left="%.2fcm"/></style:list-level-properties></text:list-level-style-number>`, l, 0.6+0.8*float64(l), 0.6+0.8*float64(l))
	}
	return b.String()
}()

const odtStyles = `<style:default-style style:family="paragraph"><style:text-properties style:font-name="Liberation Sans" fo:font-size="11pt"/></style:default-style>` +
	`<style:style style:name="Standard" style:family="paragraph" style:class="text"/>` +
	`<style:style style:name="Text_20_body" style:display-name="Text body" style:family="paragraph" style:parent-style-name="Standard" style:class="text"><style:paragraph-properties fo:margin-top="0cm" fo:margin-bottom="0.2cm" fo:line-height="120%"/></style:style>` +
	`<style:style style:name="List_20_Contents" style:display-name="List Contents" style:family="paragraph" style:parent-style-name="Standard"><style:paragraph-properties fo:margin-bottom="0.05cm"/></style:style>` +
	`<style:style style:name="TableHeading" style:display-name="Table Heading" style:family="paragraph" style:parent-style-name="Text_20_body"><style:text-properties fo:font-weight="bold"/></style:style>` +
	`<style:style style:name="Quotations" style:family="paragraph" style:parent-style-name="Standard"><style:paragraph-properties fo:margin-left="1cm"/><style:text-properties fo:font-style="italic" fo:color="#555b66"/></style:style>` +
	`<style:style style:name="Preformatted_20_Text" style:display-name="Preformatted Text" style:family="paragraph" style:parent-style-name="Standard"><style:paragraph-properties fo:background-color="#f0f0f0" fo:margin="0cm"/><style:text-properties fo:font-family="'Liberation Mono', monospace" fo:font-size="9.5pt"/></style:style>` +
	`<style:style style:name="Heading_20_1" style:display-name="Heading 1" style:family="paragraph" style:parent-style-name="Standard" style:next-style-name="Text_20_body" style:default-outline-level="1"><style:paragraph-properties fo:margin-top="0.6cm" fo:margin-bottom="0.2cm" fo:keep-with-next="always"/><style:text-properties fo:font-size="18pt" fo:font-weight="bold" fo:color="#2b3a67"/></style:style>` +
	`<style:style style:name="Heading_20_2" style:display-name="Heading 2" style:family="paragraph" style:parent-style-name="Standard" style:next-style-name="Text_20_body" style:default-outline-level="2"><style:paragraph-properties fo:margin-top="0.5cm" fo:margin-bottom="0.15cm" fo:keep-with-next="always"/><style:text-properties fo:font-size="15pt" fo:font-weight="bold" fo:color="#2b3a67"/></style:style>` +
	`<style:style style:name="Heading_20_3" style:display-name="Heading 3" style:family="paragraph" style:parent-style-name="Standard" style:next-style-name="Text_20_body" style:default-outline-level="3"><style:paragraph-properties fo:margin-top="0.4cm" fo:margin-bottom="0.1cm" fo:keep-with-next="always"/><style:text-properties fo:font-size="13pt" fo:font-weight="bold"/></style:style>` +
	`<style:style style:name="Heading_20_4" style:display-name="Heading 4" style:family="paragraph" style:parent-style-name="Standard" style:next-style-name="Text_20_body" style:default-outline-level="4"><style:paragraph-properties fo:keep-with-next="always"/><style:text-properties fo:font-size="12pt" fo:font-weight="bold" fo:font-style="italic"/></style:style>`
