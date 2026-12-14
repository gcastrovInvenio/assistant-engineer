// Package form turns a round of questions into the HTML the local page shows.
// It only builds text: the page, its styles and its script are embedded files,
// and nothing here opens a port or reads the network.
package form

import (
	"embed"
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"assistantengineer/internal/diagram"
	"assistantengineer/internal/state"
)

//go:embed assets/*
var assets embed.FS

// Asset returns an embedded file.
func Asset(name string) ([]byte, error) { return assets.ReadFile("assets/" + name) }

// Texts maps a catalogue key to the sentence shown to the user.
type Texts map[string]string

// DefaultTexts is the English catalogue shipped in the plugin.
func DefaultTexts() Texts {
	b, _ := Asset("texts_en.json")
	t := Texts{}
	_ = json.Unmarshal(b, &t)
	return t
}

// Merge returns the defaults with the keys of over replacing them.
func (t Texts) Merge(over map[string]string) Texts {
	out := Texts{}
	for k, v := range t {
		out[k] = v
	}
	for k, v := range over {
		if _, known := t[k]; known && strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	return out
}

// Fill replaces {name} markers in a text.
func (t Texts) Fill(key string, kv ...string) string {
	s := t[key]
	for i := 0; i+1 < len(kv); i += 2 {
		s = strings.ReplaceAll(s, "{"+kv[i]+"}", kv[i+1])
	}
	return s
}

func esc(s string) string { return html.EscapeString(s) }

// Questions renders the cards of a round, numbered from 1.
func Questions(qs []state.Question, t Texts) string {
	var b strings.Builder
	for i, q := range qs {
		card(&b, i+1, q, t)
	}
	return b.String()
}

func card(b *strings.Builder, n int, q state.Question, t Texts) {
	id := esc(q.ID)
	title := q.Text
	if q.Type == "assumption" {
		title = t["assumptionTitle"]
	}
	fmt.Fprintf(b, `<section class="q" data-id="%s" data-type="%s"`, id, esc(q.Type))
	if q.Type == "points" {
		fmt.Fprintf(b, ` data-total="%d"`, q.Points)
	}
	if q.Type == "assumption" || q.Required {
		b.WriteString(` data-required="1"`)
	}
	b.WriteString(">\n")
	fmt.Fprintf(b, `<div class="q-head"><span class="q-num">%d.</span><p class="q-title" id="t-%s">`, n, id)
	if q.Type == "short" {
		fmt.Fprintf(b, `<label for="f-%s">%s</label>`, id, esc(title))
	} else {
		b.WriteString(esc(title))
	}
	fmt.Fprintf(b, `</p><span class="saved" aria-hidden="true">%s</span></div>`+"\n", esc(t["saved"]))
	if q.Why != "" || q.Analogy != "" || q.Detail != "" {
		fmt.Fprintf(b, `<details class="why"><summary>%s</summary>`, esc(t["why"]))
		for _, p := range []string{q.Why, q.Analogy, q.Detail} {
			if p != "" {
				fmt.Fprintf(b, "<p>%s</p>", esc(p))
			}
		}
		b.WriteString("</details>\n")
	}
	if q.Diagram != "" {
		if r, err := diagram.Render(q.Diagram); err == nil {
			fmt.Fprintf(b, `<div class="q-body diagram">%s</div>`+"\n", r.SVG)
		}
	}
	switch q.Type {
	case "single":
		fmt.Fprintf(b, `<div class="q-body" role="radiogroup" aria-labelledby="t-%s">`, id)
		choices(b, q, t, "radio", true)
		b.WriteString("</div>\n")
	case "multi":
		fmt.Fprintf(b, `<div class="q-body" role="group" aria-labelledby="t-%s">`, id)
		choices(b, q, t, "checkbox", false)
		b.WriteString("</div>\n")
	case "scale":
		lo, hi := q.Min, q.Max
		if lo == 0 && hi == 0 {
			lo, hi = 1, 5
		}
		fmt.Fprintf(b, `<div class="q-body"><div class="scale" role="radiogroup" aria-labelledby="t-%s">`, id)
		for v := lo; v <= hi; v++ {
			fmt.Fprintf(b, `<label><input type="radio" name="%s" value="%d"><span>%d</span></label>`, id, v, v)
		}
		b.WriteString("</div>")
		if q.LowLabel != "" || q.HighLabel != "" {
			fmt.Fprintf(b, `<div class="scale-ends"><span>%s</span><span>%s</span></div>`, esc(q.LowLabel), esc(q.HighLabel))
		}
		b.WriteString("</div>\n")
	case "points":
		fmt.Fprintf(b, `<div class="q-body" role="group" aria-labelledby="t-%s">`, id)
		for _, o := range q.Options {
			fmt.Fprintf(b, `<div class="points-row" data-value="%s"><span>%s</span><span class="stepper"><button type="button" data-d="-1" aria-label="−1 %s">−</button><output>0</output><button type="button" data-d="1" aria-label="+1 %s">+</button></span></div>`,
				esc(o.Value), esc(o.Label), esc(o.Label), esc(o.Label))
		}
		fmt.Fprintf(b, `<p class="points-left" aria-live="polite" data-one="%s" data-many="%s"></p></div>`+"\n",
			esc(t["pointsLeftOne"]), esc(t["pointsLeft"]))
	case "short":
		fmt.Fprintf(b, `<div class="q-body"><input type="text" id="f-%s" maxlength="%d" placeholder="%s"><div class="hint"><span class="count">0</span>/%d</div></div>`+"\n",
			id, state.MaxShortAnswer, esc(t["shortPlaceholder"]), state.MaxShortAnswer)
	case "assumption":
		fmt.Fprintf(b, `<div class="q-body"><p class="statement">%s</p><p class="assume-ask" id="a-%s">%s</p>`, esc(q.Text), id, esc(t["assumptionAsk"]))
		fmt.Fprintf(b, `<div class="yesno" role="radiogroup" aria-labelledby="a-%s"><label class="choice"><input type="radio" name="%s" value="yes"> %s</label><label class="choice"><input type="radio" name="%s" value="no"> %s</label></div>`,
			id, id, esc(t["assumptionYes"]), id, esc(t["assumptionNo"]))
		fmt.Fprintf(b, `<div class="correction" hidden><textarea maxlength="%d" aria-label="%s" placeholder="%s"></textarea><div class="hint"><span class="count">0</span>/%d</div></div></div>`+"\n",
			state.MaxShortAnswer, esc(t["correctionLabel"]), esc(t["shortPlaceholder"]), state.MaxShortAnswer)
	}
	b.WriteString("</section>\n")
}

func choices(b *strings.Builder, q state.Question, t Texts, kind string, delegate bool) {
	id := esc(q.ID)
	for _, o := range q.Options {
		fmt.Fprintf(b, `<label class="choice"><input type="%s" name="%s" value="%s"> %s`, kind, id, esc(o.Value), esc(o.Label))
		if o.Hint != "" {
			fmt.Fprintf(b, ` <small class="hint-inline">%s</small>`, esc(o.Hint))
		}
		b.WriteString("</label>")
	}
	if delegate {
		fmt.Fprintf(b, `<label class="choice delegate"><input type="%s" name="%s" value="delegate"> %s</label>`, kind, id, esc(t["optDelegate"]))
	}
	fmt.Fprintf(b, `<label class="choice"><input type="%s" name="%s" value="other"> %s</label>`, kind, id, esc(t["optOther"]))
	fmt.Fprintf(b, `<div class="other-text" hidden><input type="text" maxlength="%d" placeholder="%s" aria-label="%s"></div>`,
		state.MaxShortAnswer, esc(t["otherPlaceholder"]), esc(t["optOther"]))
}

// Shell is the page around the questions. The script reads the texts from the
// JSON in #texts and swaps the screens (loading, form, end) without reloading.
func Shell(t Texts) string {
	tj, _ := json.Marshal(t)
	page, _ := Asset("page.html")
	s := string(page)
	s = strings.ReplaceAll(s, "{{title}}", esc(t["pageTitle"]))
	s = strings.ReplaceAll(s, "{{themeToDark}}", esc(t["themeToDark"]))
	s = strings.ReplaceAll(s, "{{loading}}", esc(t["loading"]))
	s = strings.ReplaceAll(s, "{{submit}}", esc(t["submit"]))
	// "</" inside JSON in a script block would end it early.
	s = strings.ReplaceAll(s, "{{texts}}", strings.ReplaceAll(string(tj), "</", `<\/`))
	return s
}
