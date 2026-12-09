package diagram

import (
	"bytes"
	"encoding/xml"
	"image/png"
	"os"
	"strings"
	"testing"
)

const sample = `title: How an order travels
direction: LR
cust: Customer | places the order and pays
shop: Shop | prepares the candle
courier: Courier | takes it home
cust -> shop: order
shop -> courier: package ready
cust -> courier: pickup point
courier -> cust: delivered
`

func TestRenderProducesValidSVGAndPNG(t *testing.T) { // StR-14
	res, err := Render(sample)
	if err != nil {
		t.Fatal(err)
	}
	if err := xml.Unmarshal(res.SVG, new(struct{ XMLName xml.Name })); err != nil {
		t.Fatalf("svg is not well-formed: %v", err)
	}
	if !strings.Contains(string(res.SVG), "Customer") {
		t.Error("svg misses a label")
	}
	img, err := png.Decode(bytes.NewReader(res.PNG))
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() < 300 || img.Bounds().Dy() < 100 {
		t.Errorf("unexpected png size %v", img.Bounds())
	}
	if res.Unsupported != "" {
		t.Errorf("plain ASCII should be fully drawable, got %q", res.Unsupported)
	}
	if dir := os.Getenv("AE_DIAGRAM_DUMP"); dir != "" { // handy while developing
		_ = os.WriteFile(dir+"/sample.png", res.PNG, 0o644)
		_ = os.WriteFile(dir+"/sample.svg", res.SVG, 0o644)
	}
}

func TestTopToBottomAndAccents(t *testing.T) {
	res, err := Render("direction: TB\ntitle: Ñandú, ¿qué pasó?\na: Pedido | está listo\nb: Envío\na -> b: ya está")
	if err != nil {
		t.Fatal(err)
	}
	if res.Unsupported != "" {
		t.Errorf("Spanish accents must be drawable, got %q", res.Unsupported)
	}
}

func TestUnsupportedScriptIsReported(t *testing.T) {
	res, err := Render("a: 日本語 -> b")
	if err == nil && res.Unsupported == "" {
		t.Error("characters outside the font must be reported")
	}
}

func TestParseErrors(t *testing.T) {
	if _, err := Parse("this is not valid"); err == nil {
		t.Error("garbage must be rejected")
	}
	if _, err := Parse("title: only a title"); err == nil {
		t.Error("a diagram without nodes must be rejected")
	}
	if _, err := Parse("direction: sideways\na: b"); err == nil {
		t.Error("bad direction must be rejected")
	}
}

func TestLongJumpAndLoop(t *testing.T) {
	_, err := Render("a -> b\nb -> c\nc -> d\na -> d: skip\nd -> a: again")
	if err != nil {
		t.Fatal(err)
	}
}
