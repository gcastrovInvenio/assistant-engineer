package diagram

import (
	"bytes"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

// Palette (light, printable).
var (
	cBG     = color.RGBA{255, 255, 255, 255}
	cNode   = color.RGBA{238, 243, 255, 255}
	cStroke = color.RGBA{59, 91, 219, 255}
	cText   = color.RGBA{27, 27, 31, 255}
	cNote   = color.RGBA{85, 91, 102, 255}
	cEdge   = color.RGBA{92, 99, 112, 255}
	cBack   = color.RGBA{190, 110, 30, 255}
)

func hex(c color.RGBA) string { return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B) }

// Result is what Render returns.
type Result struct {
	SVG         []byte
	PNG         []byte
	Width       int
	Height      int
	Unsupported string // characters the PNG could not draw
}

// Render draws a diagram description into SVG and PNG.
func Render(src string) (*Result, error) {
	sp, err := Parse(src)
	if err != nil {
		return nil, err
	}
	lay := Compute(sp)
	res := &Result{SVG: drawSVG(lay), Width: int(math.Ceil(lay.W)), Height: int(math.Ceil(lay.H))}
	var allText strings.Builder
	allText.WriteString(sp.Title)
	for _, n := range sp.Nodes {
		allText.WriteString(n.Label + n.Note)
	}
	for _, e := range sp.Edges {
		allText.WriteString(e.Label)
	}
	if u := Unsupported(allText.String()); len(u) > 0 {
		res.Unsupported = string(u)
	}
	res.PNG, err = drawPNG(lay)
	return res, err
}

// ---------------- SVG ----------------

func drawSVG(l *Layout) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%.0f" height="%.0f" viewBox="0 0 %.0f %.0f" font-family="DejaVu Sans Mono, Menlo, Consolas, monospace" font-size="20">`+"\n", l.W, l.H, l.W, l.H)
	fmt.Fprintf(&b, `<rect width="100%%" height="100%%" fill="%s"/>`+"\n", hex(cBG))
	fmt.Fprintf(&b, `<defs><marker id="a" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse"><path d="M0,0 L10,5 L0,10 z" fill="%s"/></marker></defs>`+"\n", hex(cEdge))
	text := func(x, y float64, s string, c color.RGBA, bold bool) {
		w := ""
		if bold {
			w = ` font-weight="bold"`
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" fill="%s"%s>%s</text>`+"\n", x, y+16, hex(c), w, html.EscapeString(s))
	}
	for i, t := range l.Title {
		text(l.W/2-float64(len([]rune(t)))*cw/2, l.TitleY+float64(i)*lh, t, cText, true)
	}
	for _, e := range l.Edges {
		col := cEdge
		if e.back {
			col = cBack
		}
		var d strings.Builder
		for i, p := range e.pts {
			if i == 0 {
				fmt.Fprintf(&d, "M%.1f,%.1f", p.X, p.Y)
			} else {
				fmt.Fprintf(&d, " L%.1f,%.1f", p.X, p.Y)
			}
		}
		fmt.Fprintf(&b, `<path d="%s" fill="none" stroke="%s" stroke-width="2" marker-end="url(#a)"/>`+"\n", d.String(), hex(col))
		for i, ln := range e.label {
			w := float64(len([]rune(ln)))*cw + 8
			y := e.lpos.Y - float64(len(e.label))*lh/2 + float64(i)*lh
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"/>`+"\n", e.lpos.X-w/2, y+1, w, lh-2, hex(cBG))
			text(e.lpos.X-w/2+4, y, ln, cNote, false)
		}
	}
	for _, n := range l.Nodes {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="10" fill="%s" stroke="%s" stroke-width="2"/>`+"\n", n.x, n.y, n.w, n.h, hex(cNode), hex(cStroke))
		y := n.y + padY
		for _, ln := range n.label {
			text(n.x+n.w/2-float64(len([]rune(ln)))*cw/2, y, ln, cText, true)
			y += lh
		}
		y += 6
		for _, ln := range n.note {
			text(n.x+n.w/2-float64(len([]rune(ln)))*cw/2, y, ln, cNote, false)
			y += lh
		}
	}
	b.WriteString("</svg>\n")
	return []byte(b.String())
}

// ---------------- PNG ----------------

const (
	ss    = 4 // drawing scale (super-sampling)
	outSc = 2 // final PNG scale relative to logical pixels
)

type raster struct{ img *image.RGBA }

func (r *raster) fillRect(x0, y0, x1, y1 float64, c color.RGBA) {
	ix0, iy0 := int(math.Round(x0*ss)), int(math.Round(y0*ss))
	ix1, iy1 := int(math.Round(x1*ss)), int(math.Round(y1*ss))
	b := r.img.Bounds()
	for y := max(iy0, b.Min.Y); y < min(iy1, b.Max.Y); y++ {
		for x := max(ix0, b.Min.X); x < min(ix1, b.Max.X); x++ {
			r.img.SetRGBA(x, y, c)
		}
	}
}

func (r *raster) roundRect(x, y, w, h, rad, sw float64, fill, stroke color.RGBA) {
	in := func(px, py, x, y, w, h, rad float64) bool {
		if px < x || px >= x+w || py < y || py >= y+h {
			return false
		}
		cx, cy := math.Min(math.Max(px, x+rad), x+w-rad), math.Min(math.Max(py, y+rad), y+h-rad)
		return (px-cx)*(px-cx)+(py-cy)*(py-cy) <= rad*rad
	}
	b := r.img.Bounds()
	for py := max(int((y-1)*ss), b.Min.Y); py < min(int((y+h+1)*ss), b.Max.Y); py++ {
		for px := max(int((x-1)*ss), b.Min.X); px < min(int((x+w+1)*ss), b.Max.X); px++ {
			fx, fy := (float64(px)+0.5)/ss, (float64(py)+0.5)/ss
			switch {
			case in(fx, fy, x+sw, y+sw, w-2*sw, h-2*sw, rad-sw):
				r.img.SetRGBA(px, py, fill)
			case in(fx, fy, x, y, w, h, rad):
				r.img.SetRGBA(px, py, stroke)
			}
		}
	}
}

func (r *raster) segment(a, b Pt, w float64, c color.RGBA) {
	if a.X == b.X || a.Y == b.Y {
		r.fillRect(math.Min(a.X, b.X)-w/2, math.Min(a.Y, b.Y)-w/2, math.Max(a.X, b.X)+w/2, math.Max(a.Y, b.Y)+w/2, c)
		return
	}
	n := int(math.Hypot(b.X-a.X, b.Y-a.Y) * ss)
	for i := 0; i <= n; i++ {
		t := float64(i) / float64(n)
		x, y := a.X+(b.X-a.X)*t, a.Y+(b.Y-a.Y)*t
		r.fillRect(x-w/2, y-w/2, x+w/2, y+w/2, c)
	}
}

func (r *raster) arrowHead(from, to Pt, c color.RGBA) {
	dx, dy := to.X-from.X, to.Y-from.Y
	n := math.Hypot(dx, dy)
	if n == 0 {
		return
	}
	dx, dy = dx/n, dy/n
	const L, W = 12.0, 6.0
	bx, by := to.X-dx*L, to.Y-dy*L
	p1 := Pt{bx - dy*W, by + dx*W}
	p2 := Pt{bx + dy*W, by - dx*W}
	minX, maxX := math.Min(to.X, math.Min(p1.X, p2.X)), math.Max(to.X, math.Max(p1.X, p2.X))
	minY, maxY := math.Min(to.Y, math.Min(p1.Y, p2.Y)), math.Max(to.Y, math.Max(p1.Y, p2.Y))
	sign := func(a, b, c Pt) float64 { return (a.X-c.X)*(b.Y-c.Y) - (b.X-c.X)*(a.Y-c.Y) }
	for py := int(minY * ss); py <= int(maxY*ss); py++ {
		for px := int(minX * ss); px <= int(maxX*ss); px++ {
			p := Pt{(float64(px) + 0.5) / ss, (float64(py) + 0.5) / ss}
			d1, d2, d3 := sign(p, to, p1), sign(p, p1, p2), sign(p, p2, to)
			neg := d1 < 0 || d2 < 0 || d3 < 0
			pos := d1 > 0 || d2 > 0 || d3 > 0
			if !(neg && pos) && image.Pt(px, py).In(r.img.Bounds()) {
				r.img.SetRGBA(px, py, c)
			}
		}
	}
}

// text draws a string with its top-left capital line at (x, y); cell = 2 logical px.
func (r *raster) text(x, y float64, s string, c color.RGBA, bold bool) {
	s = Normalize(s)
	cell := 2.0
	adv := 6 * cell
	for i, ch := range []rune(s) {
		pts, ok := pixels(ch)
		if !ok {
			pts, _ = pixels('?')
		}
		gx := x + float64(i)*adv
		for _, p := range pts {
			px, py := gx+float64(p[0])*cell, y+float64(p[1])*cell
			r.fillRect(px, py, px+cell, py+cell, c)
			if bold {
				r.fillRect(px+0.5, py, px+cell+0.5, py+cell, c)
			}
		}
	}
}

func drawPNG(l *Layout) ([]byte, error) {
	w, h := int(math.Ceil(l.W)), int(math.Ceil(l.H))
	r := &raster{img: image.NewRGBA(image.Rect(0, 0, w*ss, h*ss))}
	r.fillRect(0, 0, l.W, l.H, cBG)
	for i, t := range l.Title {
		r.text(l.W/2-float64(len([]rune(t)))*cw/2, l.TitleY+float64(i)*lh+2, t, cText, true)
	}
	for _, e := range l.Edges {
		col := cEdge
		if e.back {
			col = cBack
		}
		for i := 0; i+1 < len(e.pts); i++ {
			r.segment(e.pts[i], e.pts[i+1], 2, col)
		}
		if n := len(e.pts); n >= 2 {
			r.arrowHead(e.pts[n-2], e.pts[n-1], col)
		}
		for i, ln := range e.label {
			lw := float64(len([]rune(ln)))*cw + 8
			y := e.lpos.Y - float64(len(e.label))*lh/2 + float64(i)*lh
			r.fillRect(e.lpos.X-lw/2, y+1, e.lpos.X+lw/2, y+lh-1, cBG)
			r.text(e.lpos.X-lw/2+4, y+4, ln, cNote, false)
		}
	}
	for _, n := range l.Nodes {
		r.roundRect(n.x, n.y, n.w, n.h, 10, 2, cNode, cStroke)
		y := n.y + padY
		for _, ln := range n.label {
			r.text(n.x+n.w/2-float64(len([]rune(ln)))*cw/2, y+4, ln, cText, true)
			y += lh
		}
		y += 6
		for _, ln := range n.note {
			r.text(n.x+n.w/2-float64(len([]rune(ln)))*cw/2, y+4, ln, cNote, false)
			y += lh
		}
	}
	// box-filter down from ss to outSc
	f := ss / outSc
	out := image.NewRGBA(image.Rect(0, 0, w*outSc, h*outSc))
	for y := 0; y < h*outSc; y++ {
		for x := 0; x < w*outSc; x++ {
			var sr, sg, sb int
			for dy := 0; dy < f; dy++ {
				for dx := 0; dx < f; dx++ {
					c := r.img.RGBAAt(x*f+dx, y*f+dy)
					sr, sg, sb = sr+int(c.R), sg+int(c.G), sb+int(c.B)
				}
			}
			n := f * f
			out.SetRGBA(x, y, color.RGBA{uint8(sr / n), uint8(sg / n), uint8(sb / n), 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
