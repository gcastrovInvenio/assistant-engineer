package ui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

const round = `# phase: brs
# title: First round
? brs-users single | Who will use it?
- me | Me
- team | My team
crucial: x
? brs-name short | Name?
crucial: y
`

type env struct {
	t    *testing.T
	dir  string
	s    *Server
	c    *http.Client
	base string
}

func setup(t *testing.T) *env {
	t.Helper()
	dir := t.TempDir()
	if _, err := state.Init(dir); err != nil {
		t.Fatal(err)
	}
	b, probs := questions.Parse(round)
	if len(probs) > 0 {
		t.Fatal(probs)
	}
	for i := range b.Questions {
		b.Questions[i].Phase = "brs"
	}
	if _, err := questions.Mutate(dir, func(st *questions.Store, sv *state.State) error {
		st.Rounds = append(st.Rounds, questions.Round{N: 1, Phase: "brs", Title: b.Title, Status: questions.Published, Shown: true, Questions: b.Questions})
		sv.Queue = b.Questions
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	go s.Run()
	t.Cleanup(s.Close)
	c := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return &env{t, dir, s, c, fmt.Sprintf("http://127.0.0.1:%d", s.Port())}
}

func (e *env) do(method, path string, body string, hdr map[string]string) (*http.Response, string) {
	e.t.Helper()
	req, _ := http.NewRequest(method, e.base+path, strings.NewReader(body))
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := e.c.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// login uses the token of the link, as the browser would, and returns the cookie.
func (e *env) login() string {
	e.t.Helper()
	i := ReadInfo(e.dir)
	for n := 0; i == nil && n < 50; n++ {
		time.Sleep(20 * time.Millisecond)
		i = ReadInfo(e.dir)
	}
	if i == nil {
		e.t.Fatal("ui.json was not written")
	}
	resp, _ := e.do("GET", "/?t="+i.Link, "", nil)
	for _, c := range resp.Cookies() {
		if c.Name == "ae" {
			return "ae=" + c.Value
		}
	}
	e.t.Fatalf("no cookie: %d", resp.StatusCode)
	return ""
}

func (e *env) api(cookie, method, path, body string) (*http.Response, map[string]any) {
	e.t.Helper()
	resp, raw := e.do(method, path, body, map[string]string{"Cookie": cookie, "X-AE": "1", "Content-Type": "application/json"})
	var m map[string]any
	_ = json.Unmarshal([]byte(raw), &m)
	return resp, m
}

// SwR-100: the page listens on the loopback address only and writes ui.json for the agent alone.
func TestListensOnLoopbackAndWritesAPrivateInfoFile(t *testing.T) {
	e := setup(t)
	if !strings.HasPrefix(e.s.ln.Addr().String(), "127.0.0.1:") {
		t.Fatalf("must listen on 127.0.0.1 only: %s", e.s.ln.Addr())
	}
	e.login()
	fi, err := os.Stat(InfoPath(e.dir))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Fatalf("ui.json is private: %v", fi.Mode().Perm())
	}
	e.s.Close()
	for n := 0; n < 50 && ReadInfo(e.dir) != nil; n++ {
		time.Sleep(20 * time.Millisecond)
	}
	if ReadInfo(e.dir) != nil {
		t.Fatal("ui.json goes away with the server")
	}
}

// SwR-101: a one-time token becomes an HttpOnly, SameSite=Strict cookie; nothing else opens the page.
func TestTokenIsOneTimeAndBecomesACookie(t *testing.T) {
	e := setup(t)
	if r, _ := e.do("GET", "/", "", nil); r.StatusCode != 404 {
		t.Fatalf("no cookie, no page: %d", r.StatusCode)
	}
	if r, _ := e.do("GET", "/?t=wrong", "", nil); r.StatusCode != 404 {
		t.Fatalf("a wrong token is refused: %d", r.StatusCode)
	}
	i := ReadInfo(e.dir)
	for n := 0; i == nil && n < 50; n++ {
		time.Sleep(20 * time.Millisecond)
		i = ReadInfo(e.dir)
	}
	r, _ := e.do("GET", "/?t="+i.Link, "", nil)
	if r.StatusCode != http.StatusSeeOther {
		t.Fatalf("a good token redirects: %d", r.StatusCode)
	}
	var ck *http.Cookie
	for _, c := range r.Cookies() {
		ck = c
	}
	if ck == nil || !ck.HttpOnly || ck.SameSite != http.SameSiteStrictMode {
		t.Fatalf("cookie must be HttpOnly and SameSite=Strict: %+v", ck)
	}
	if r, _ := e.do("GET", "/?t="+i.Link, "", nil); r.StatusCode != 404 {
		t.Fatal("a token works once")
	}
	if j := ReadInfo(e.dir); j == nil || j.Link == i.Link {
		t.Fatal("a fresh link token is ready for the next link the agent shows")
	}
	r, body := e.do("GET", "/", "", map[string]string{"Cookie": "ae=" + ck.Value})
	if r.StatusCode != 200 || !strings.Contains(body, `id="app"`) {
		t.Fatalf("with the cookie the page opens: %d", r.StatusCode)
	}
	for k, want := range map[string]string{"Content-Security-Policy": "default-src 'self'; frame-ancestors 'none'", "X-Content-Type-Options": "nosniff", "Referrer-Policy": "no-referrer", "Cache-Control": "no-store"} {
		if r.Header.Get(k) != want {
			t.Errorf("%s = %q", k, r.Header.Get(k))
		}
	}
}

// SwR-101: other hosts, other origins and requests without the header are refused.
func TestRequestChecks(t *testing.T) {
	e := setup(t)
	ck := e.login()
	if r, _ := e.do("GET", "/api/state", "", map[string]string{"Cookie": ck, "X-AE": "1", "Host": "evil.example:80"}); r.StatusCode != 404 {
		t.Fatalf("a wrong Host is refused (DNS rebinding): %d", r.StatusCode)
	}
	if r, _ := e.do("POST", "/api/theme", `{"theme":"dark"}`, map[string]string{"Cookie": ck, "X-AE": "1", "Content-Type": "application/json", "Origin": "http://evil.example"}); r.StatusCode != 403 {
		t.Fatalf("a foreign Origin is refused: %d", r.StatusCode)
	}
	if r, _ := e.do("POST", "/api/theme", `{"theme":"dark"}`, map[string]string{"Cookie": ck, "Content-Type": "application/json"}); r.StatusCode != 404 {
		t.Fatalf("no custom header, no answer: %d", r.StatusCode)
	}
	if r, _ := e.do("POST", "/api/theme", `{"theme":"dark"}`, map[string]string{"Cookie": ck, "X-AE": "1", "Content-Type": "text/plain"}); r.StatusCode != 415 {
		t.Fatalf("only JSON is accepted: %d", r.StatusCode)
	}
	if r, _ := e.do("POST", "/api/theme", `{"theme":"dark"}`, map[string]string{"Cookie": ck, "X-AE": "1", "Content-Type": "application/json", "Sec-Fetch-Site": "cross-site"}); r.StatusCode != 403 {
		t.Fatalf("a cross-site request is refused: %d", r.StatusCode)
	}
	if r, _ := e.do("GET", "/api/state", "", map[string]string{"X-AE": "1"}); r.StatusCode != 404 {
		t.Fatalf("no cookie, no state: %d", r.StatusCode)
	}
	big := `{"round":1,"id":"brs-name","value":"` + strings.Repeat("a", 20000) + `"}`
	if r, m := e.api(ck, "POST", "/api/answer", big); r.StatusCode != 400 || m["ok"] != false {
		t.Fatalf("a big body is refused: %d %v", r.StatusCode, m)
	}
	if r, _ := e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-name","value":"x","extra":1}`); r.StatusCode != 400 {
		t.Fatalf("unknown fields are refused: %d", r.StatusCode)
	}
	for _, p := range []string{"/state.json", "/.assistantengineer/state.json", "/assets/questions.json", "/api/unknown", "/robots.txt"} {
		if r, _ := e.do("GET", p, "", map[string]string{"Cookie": ck, "X-AE": "1"}); r.StatusCode != 404 {
			t.Errorf("%s must be 404, got %d", p, r.StatusCode)
		}
	}
	if r, _ := e.do("GET", "/assets/../state.json", "", map[string]string{"Cookie": ck}); r.StatusCode == 200 {
		t.Fatal("a path that climbs out of the assets is never served")
	}
	if r, _ := e.do("GET", "/assets/page.js", "", map[string]string{"Cookie": ck}); r.StatusCode != 200 || !strings.Contains(r.Header.Get("Content-Type"), "javascript") {
		t.Fatalf("the page script is served: %d", r.StatusCode)
	}
	if r, _ := e.do("DELETE", "/api/state", "", map[string]string{"Cookie": ck, "X-AE": "1"}); r.StatusCode < 400 {
		t.Fatalf("only the listed methods work: %d", r.StatusCode)
	}
}

// SwR-102: the page shows the round, saves answers one by one with the same rules as the chat, and sends the round.
func TestAnswerAndSubmitFlow(t *testing.T) {
	e := setup(t)
	ck := e.login()
	_, st := e.api(ck, "GET", "/api/state", "")
	if st["state"] != "form" || st["round"] != float64(1) || st["title"] != "First round" || !strings.Contains(st["html"].(string), `data-id="brs-users"`) {
		t.Fatalf("state: %v", st)
	}
	if r, m := e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-users","value":"nope"}`); r.StatusCode != 400 {
		t.Fatalf("an invalid answer is refused like in the chat: %v", m)
	}
	if r, _ := e.api(ck, "POST", "/api/answer", `{"round":2,"id":"brs-users","value":"me"}`); r.StatusCode != 400 {
		t.Fatal("answers for another round are refused")
	}
	if r, _ := e.api(ck, "POST", "/api/answer", `{"round":1,"id":"other","value":"me"}`); r.StatusCode != 400 {
		t.Fatal("answers for a question that is not in the round are refused")
	}
	if r, _ := e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-users","value":"other:`+strings.Repeat("a", 201)+`"}`); r.StatusCode != 400 {
		t.Fatal("the free-text choice has the same limit as a short answer")
	}
	if r, m := e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-users","value":"other:A tiny shop"}`); r.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("the free-text choice is saved: %v", m)
	}
	if r, m := e.api(ck, "POST", "/api/submit", `{"round":1}`); r.StatusCode != 400 || m["missing"] == nil {
		t.Fatalf("an incomplete round cannot be sent: %v", m)
	}
	e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-users","value":{"delegate":true}}`)
	e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-name","value":"Luna"}`)
	_, st = e.api(ck, "GET", "/api/state", "")
	saved := st["answers"].(map[string]any)
	if saved["brs-name"] != "Luna" || saved["brs-users"].(map[string]any)["delegate"] != true {
		t.Fatalf("saved answers come back when the page is reloaded: %v", saved)
	}
	sv, _ := state.Load(e.dir)
	if _, a := sv.FindAnswer("brs-name"); a == nil || a.Via != state.ViaUI || a.Source != state.SourceUser {
		t.Fatalf("answers carry where they came from: %+v", a)
	}
	if _, a := sv.FindAnswer("brs-users"); a == nil || a.Source != state.SourceDelegated || a.Value != nil {
		t.Fatalf("delegating is recorded as delegated: %+v", a)
	}
	if r, m := e.api(ck, "POST", "/api/submit", `{"round":1}`); r.StatusCode != 200 || m["ok"] != true {
		t.Fatalf("a complete round is sent: %v", m)
	}
	store, _ := questions.Load(e.dir)
	if r := store.Round(1); r.Status != questions.Answered || r.EndedAt == "" {
		t.Fatalf("the round is answered and has an end time: %+v", r)
	}
	if _, st = e.api(ck, "GET", "/api/state", ""); st["state"] != "wait" {
		t.Fatalf("after sending the page waits for the next round: %v", st)
	}
	if r, _ := e.api(ck, "POST", "/api/answer", `{"round":1,"id":"brs-name","value":"Late"}`); r.StatusCode != 400 {
		t.Fatal("a sent round cannot be changed")
	}
	// the end states
	questions.Mutate(e.dir, func(s *questions.Store, _ *state.State) error { s.Done = true; return nil })
	if _, st = e.api(ck, "GET", "/api/state", ""); st["state"] != "done" {
		t.Fatalf("done: %v", st)
	}
	questions.Mutate(e.dir, func(s *questions.Store, _ *state.State) error { s.Done, s.UseChat = false, true; return nil })
	if _, st = e.api(ck, "GET", "/api/state", ""); st["state"] != "use_chat" {
		t.Fatalf("use_chat: %v", st)
	}
}

// SwR-103: the theme goes into the project and comes back when the page opens, even on a new port.
func TestThemeIsKeptInTheProject(t *testing.T) {
	e := setup(t)
	ck := e.login()
	if r, _ := e.api(ck, "POST", "/api/theme", `{"theme":"purple"}`); r.StatusCode != 400 {
		t.Fatal("only light or dark")
	}
	e.api(ck, "POST", "/api/theme", `{"theme":"dark"}`)
	if LoadConfig(e.dir).Theme != "dark" {
		t.Fatal("the theme is saved in config.json")
	}
	_, js := e.do("GET", "/assets/theme.js", "", map[string]string{"Cookie": ck})
	if !strings.HasPrefix(js, `window.AE_THEME = "dark";`) {
		t.Fatalf("theme.js starts with the saved theme: %.60s", js)
	}
}

// SwR-104: the page stops by itself.
func TestStopsWhenIdleOrFinished(t *testing.T) {
	e := setup(t)
	e.s.Idle = 50 * time.Millisecond
	time.Sleep(80 * time.Millisecond)
	if !e.s.shouldStop() {
		t.Fatal("after the idle time the server stops")
	}
	e.s.touch()
	e.s.Idle = time.Hour
	if e.s.shouldStop() {
		t.Fatal("activity keeps it running")
	}
	questions.Mutate(e.dir, func(s *questions.Store, _ *state.State) error { s.Done = true; return nil })
	if e.s.shouldStop() {
		t.Fatal("the page gets a moment to show its last screen")
	}
	e.s.mu.Lock()
	e.s.endedAt = time.Now().Add(-time.Minute)
	e.s.mu.Unlock()
	if !e.s.shouldStop() {
		t.Fatal("when the questions are done the server stops")
	}
	if IdleLimit != 2*time.Hour {
		t.Fatal("the idle limit is two hours")
	}
}

// SwR-105: translated texts are checked before they are saved.
func TestTextsAreValidated(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(dir+"/.assistantengineer", 0o755)
	for name, in := range map[string]map[string]string{
		"unknown key":    {"hack": "x"},
		"lost marker":    {"progress": "respondidas"},
		"extra marker":   {"submit": "Enviar {n}"},
		"empty":          {"submit": " "},
		"too long":       {"submit": strings.Repeat("a", 301)},
		"changed marker": {"progress": "{a} de {b}"},
	} {
		if SetTexts(dir, in) == nil {
			t.Errorf("%s must be refused", name)
		}
	}
	if err := SetTexts(dir, map[string]string{"progress": "{n} de {m} respondidas", "submit": "Enviar respuestas"}); err != nil {
		t.Fatal(err)
	}
	tx := Texts(dir)
	if tx["submit"] != "Enviar respuestas" || tx["theme"+"ToDark"] == "" {
		t.Fatalf("the translation replaces only what was sent: %v", tx)
	}
}
