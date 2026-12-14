package form

import (
	"strings"
	"testing"

	"assistantengineer/internal/questions"
)

const round = `? q-single single | Who <will> buy?
- a | Me
- b | Them
why: It decides the design.
? q-multi multi | What for?
- x | Sell
- y | Save time
? q-scale scale 1-5 | How urgent? | Can wait | Urgent
? q-points points 10 | Spread them
- p | Price
- s | Speed
? q-short short | Name?
! q-assume | Visitors browse freely.
`

// SwR-098: every question type has its own template, text is escaped, and
// the page adds the delegate and other choices.
func TestEveryQuestionTypeHasATemplate(t *testing.T) {
	b, probs := questions.Parse(round)
	if len(probs) != 0 {
		t.Fatal(probs)
	}
	h := Questions(b.Questions, DefaultTexts())
	for _, want := range []string{
		`data-type="single"`, `data-type="multi"`, `data-type="scale"`, `data-type="points"`, `data-type="short"`, `data-type="assumption"`,
		`value="delegate"`, `value="other"`, `Who &lt;will&gt; buy?`, `class="scale-ends"`, `data-total="10"`, `maxlength="200"`, `<details class="why">`,
	} {
		if !strings.Contains(h, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(h, "<will>") {
		t.Error("question text must be escaped")
	}
	if strings.Count(h, `value="delegate"`) != 1 {
		t.Error("multi questions do not offer delegation; single ones do")
	}
}

// SwR-099: the page uses only its own files and keeps no inline script or style.
func TestPageShellHasNoInlineCodeAndTextsAreSafe(t *testing.T) {
	tx := DefaultTexts().Merge(map[string]string{"pageTitle": "</script><b>x", "unknownKey": "ignored"})
	s := Shell(tx)
	if strings.Contains(s, "</script><b>") {
		t.Fatal("texts must not be able to close the script block")
	}
	if strings.Contains(s, "style=") || strings.Contains(s, "onclick") {
		t.Fatal("no inline style or handler: the page rule forbids them")
	}
	for _, src := range []string{`/assets/page.css`, `/assets/page.js`, `/assets/theme.js`} {
		if !strings.Contains(s, src) {
			t.Errorf("missing %s", src)
		}
		if _, err := Asset(strings.TrimPrefix(src, "/assets/")); err != nil {
			t.Errorf("asset %s is not embedded", src)
		}
	}
	if _, ok := tx["unknownKey"]; ok {
		t.Fatal("only catalogue keys can be translated")
	}
}
