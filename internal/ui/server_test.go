package ui

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"assistantengineer/internal/state"
)

type harness struct {
	t      *testing.T
	dir    string
	link   string
	base   string
	client *http.Client
	out    chan *Outcome
}

func qs() []state.Question {
	return []state.Question{
		{ID: "q1", Phase: "strs", Text: "Who is it for?", Type: "single", Options: []state.Option{{Value: "me", Label: "Me"}, {Value: "team", Label: "My team"}}},
		{ID: "q2", Phase: "strs", Text: "Anything else?", Type: "short"},
	}
}

func start(t *testing.T, mut func(*Options)) *harness {
	t.Helper()
	dir := t.TempDir()
	if _, err := state.Init(dir); err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, dir: dir, out: make(chan *Outcome, 1)}
	ready := make(chan string, 1)
	opt := Options{Project: dir, Mode: "ask", Phase: "strs", Title: "t", Questions: qs(), Total: 2, NoOpen: true,
		LoadTimeout: 600 * time.Millisecond, IdleTimeout: 700 * time.Millisecond, Timeout: 10 * time.Second,
		OnListen: func(l string) { ready <- l }}
	if mut != nil {
		mut(&opt)
	}
	go func() {
		o, err := Run(context.Background(), opt)
		if err != nil {
			t.Error(err)
		}
		h.out <- o
	}()
	h.link = <-ready
	u, _ := url.Parse(h.link)
	h.base = "http://" + u.Host
	jar, _ := cookiejar.New(nil)
	h.client = &http.Client{Jar: jar, Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return h
}

func (h *harness) do(method, path, body string, hdr map[string]string) (int, string) {
	h.t.Helper()
	req, _ := http.NewRequest(method, h.base+path, strings.NewReader(body))
	for k, v := range hdr {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		h.t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func (h *harness) login() {
	h.t.Helper()
	if code, _ := h.do("GET", "/?t="+strings.SplitN(h.link, "?t=", 2)[1], "", nil); code != 302 {
		h.t.Fatalf("login should redirect, got %d", code)
	}
	if code, _ := h.do("GET", "/", "", nil); code != 200 {
		h.t.Fatalf("page should load with the cookie, got %d", code)
	}
}

func (h *harness) wait() *Outcome {
	select {
	case o := <-h.out:
		return o
	case <-time.After(8 * time.Second):
		h.t.Fatal("server did not finish")
		return nil
	}
}

var post = map[string]string{"X-AE": "1", "Content-Type": "application/json"}

func TestListensOnLoopbackOnly(t *testing.T) { // StR-15
	h := start(t, nil)
	host, _, _ := net.SplitHostPort(strings.TrimPrefix(h.base, "http://"))
	if host != "127.0.0.1" {
		t.Fatalf("must listen on 127.0.0.1, got %s", host)
	}
	h.wait()
}

func TestRequestsWithoutSessionCodeAreRejected(t *testing.T) { // StR-15
	h := start(t, nil)
	for _, p := range []string{"/", "/app.js", "/api/session", "/api/board", "/api/report"} {
		if code, _ := h.do("GET", p, "", nil); code != 403 {
			t.Errorf("GET %s without the code: want 403, got %d", p, code)
		}
	}
	if code, _ := h.do("POST", "/api/answer", `{"id":"q1","value":"me"}`, post); code != 403 {
		t.Errorf("answer without the code: want 403, got %d", code)
	}
	if code, _ := h.do("GET", "/?t=wrong", "", nil); code != 403 {
		t.Errorf("wrong code: want 403, got %d", code)
	}
	h.wait()
}

func TestHostAndOriginChecks(t *testing.T) { // DNS rebinding and cross-site requests
	h := start(t, nil)
	h.login()
	if code, _ := h.do("GET", "/api/session", "", map[string]string{"Host": "evil.example:80"}); code != 403 {
		t.Errorf("foreign Host must be rejected, got %d", code)
	}
	if code, _ := h.do("POST", "/api/ping", "{}", map[string]string{"X-AE": "1", "Origin": "http://evil.example"}); code != 403 {
		t.Errorf("foreign Origin must be rejected, got %d", code)
	}
	if code, _ := h.do("POST", "/api/ping", "{}", nil); code != 403 {
		t.Errorf("missing X-AE header must be rejected, got %d", code)
	}
	if code, _ := h.do("GET", "/api/answer", "", nil); code != 403 {
		t.Errorf("GET on a mutating route must be rejected, got %d", code)
	}
	h.wait()
}

func TestAnswerAndFinish(t *testing.T) { // StR-25
	h := start(t, nil)
	h.login()
	if code, body := h.do("GET", "/api/session", "", nil); code != 200 || !strings.Contains(body, "Who is it for?") {
		t.Fatalf("session: %d %s", code, body)
	}
	if code, _ := h.do("POST", "/api/answer", `{"id":"q1","value":"nobody"}`, post); code != 400 {
		t.Errorf("invalid option must be refused, got %d", code)
	}
	if code, _ := h.do("POST", "/api/finish", "{}", post); code != 400 {
		t.Errorf("finishing with a missing answer must be refused, got %d", code)
	}
	h.do("POST", "/api/answer", `{"id":"q1","value":"team"}`, post)
	h.do("POST", "/api/answer", `{"id":"q2","delegate":true}`, post)
	if code, _ := h.do("POST", "/api/finish", "{}", post); code != 200 {
		t.Fatalf("finish: %d", code)
	}
	o := h.wait()
	if o.Status != Complete || len(o.Remaining) != 0 {
		t.Fatalf("%+v", o)
	}
	s, _ := state.Load(h.dir)
	if _, a := s.FindAnswer("q1"); a == nil || a.Value != "team" || a.Via != "ui" {
		t.Fatalf("answer not stored: %+v", a)
	}
	if _, a := s.FindAnswer("q2"); a == nil || a.Source != state.SourceDelegated {
		t.Fatalf("delegation not stored: %+v", a)
	}
}

func TestClosingKeepsAnswers(t *testing.T) { // StR-26 (cierre)
	h := start(t, nil)
	h.login()
	h.do("POST", "/api/ping", "{}", post)
	h.do("POST", "/api/answer", `{"id":"q1","value":"me"}`, post)
	o := h.wait() // no more heartbeats: the tab was closed
	if o.Status != Closed || len(o.Answered) != 1 || len(o.Remaining) != 1 || o.Message == "" {
		t.Fatalf("%+v", o)
	}
	s, _ := state.Load(h.dir)
	if _, a := s.FindAnswer("q1"); a == nil {
		t.Fatal("the answer given before closing must be kept")
	}
}

func TestPageNeverOpenedIsReported(t *testing.T) { // StR-26 (error)
	h := start(t, nil)
	o := h.wait()
	if o.Status != NotLoaded || o.Message == "" {
		t.Fatalf("%+v", o)
	}
}

func TestSwitchToChat(t *testing.T) { // StR-27 (cambio)
	h := start(t, nil)
	h.login()
	h.do("POST", "/api/answer", `{"id":"q1","value":"me"}`, post)
	if code, _ := h.do("POST", "/api/mode", `{"mode":"chat"}`, post); code != 200 {
		t.Fatal(code)
	}
	o := h.wait()
	if o.Status != SwitchToChat {
		t.Fatalf("%+v", o)
	}
	s, _ := state.Load(h.dir)
	if s.Mode != state.ModeChat {
		t.Fatal("mode must become chat")
	}
	if _, a := s.FindAnswer("q1"); a == nil {
		t.Fatal("answers must survive the change")
	}
}

func TestSecurityHeaders(t *testing.T) {
	h := start(t, nil)
	h.login()
	req, _ := http.NewRequest("GET", h.base+"/", nil)
	resp, err := h.client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	csp := resp.Header.Get("Content-Security-Policy")
	if !strings.Contains(csp, "default-src 'none'") || strings.Contains(csp, "http") || strings.Contains(csp, "unsafe") {
		t.Errorf("weak CSP: %s", csp)
	}
	h.wait()
}

func TestParseValue(t *testing.T) { // StR-04
	pts := &state.Question{ID: "p", Type: "points", Points: 10, Options: []state.Option{{Value: "a"}, {Value: "b"}}}
	if _, err := ParseValue(pts, json.RawMessage(`{"a":6,"b":4}`)); err != nil {
		t.Error(err)
	}
	if _, err := ParseValue(pts, json.RawMessage(`{"a":6,"b":3}`)); err == nil {
		t.Error("points must add up")
	}
	sc := &state.Question{ID: "s", Type: "scale", Min: 1, Max: 5}
	if _, err := ParseValue(sc, json.RawMessage(`6`)); err == nil {
		t.Error("scale out of range")
	}
	sh := &state.Question{ID: "t", Type: "short"}
	if _, err := ParseValue(sh, json.RawMessage(`"`+strings.Repeat("x", 301)+`"`)); err == nil {
		t.Error("short answers are short")
	}
	as := &state.Question{ID: "a", Type: "assumption"}
	if _, err := ParseValue(as, json.RawMessage(`{"approved":false,"correction":""}`)); err == nil {
		t.Error("a rejection needs a correction")
	}
}

func TestI18nOverlayReachesTheInterface(t *testing.T) { // SwR-007
	dir := t.TempDir()
	state.Init(dir)
	os.MkdirAll(dir+"/.assistantengineer", 0o755)
	os.WriteFile(dir+"/.assistantengineer/i18n.json", []byte(`{"labels":{"next":"Siguiente","lang":"es"}}`), 0o644)
	h := start(t, func(o *Options) { o.Project = dir })
	h.login()
	_, body := h.do("GET", "/api/session", "", nil)
	if !strings.Contains(body, "Siguiente") {
		t.Fatalf("overlay not applied: %s", body)
	}
	h.wait()
}

func TestBoardAndSecurityEndpoints(t *testing.T) { // SwR-073
	h := start(t, func(o *Options) { o.Mode = "show" })
	h.login()
	if code, body := h.do("GET", "/api/board", "", nil); code != 200 || !strings.Contains(body, `"finished"`) {
		t.Fatalf("board: %d %s", code, body)
	}
	if code, body := h.do("GET", "/api/report", "", nil); code != 200 || !strings.Contains(body, "dependency-vulnerabilities") {
		t.Fatalf("security: %d %s", code, body)
	}
	if code, _ := h.do("POST", "/api/answer", `{"id":"q1","value":"me"}`, post); code != 400 {
		t.Errorf("a show session must not accept answers, got %d", code)
	}
	h.wait()
}

func TestQuestionOneAtATimeAndRoutes(t *testing.T) { // SwR-068, SwR-051, SwR-052
	h := start(t, func(o *Options) {})
	h.login()
	_, body := h.do("GET", "/api/question", "", nil)
	if !strings.Contains(body, `"number":1`) {
		t.Fatalf("the first question is served first: %s", body)
	}
	if code, _ := h.do("GET", "/api/diagram/..%2fstate.json", "", nil); code != 404 {
		t.Errorf("a diagram name may not leave the diagrams folder, got %d", code)
	}
	if u, _ := url.Parse(h.link); len(u.Query().Get("t")) != 64 {
		t.Errorf("the session code has 32 bytes (64 hex characters), got %d", len(u.Query().Get("t")))
	}
	if code, body := h.do("POST", "/api/answer", `{"id":"q2","value":"`+strings.Repeat("x", 201)+`"}`, post); code != 400 || !strings.Contains(body, "answer-too-long") || !strings.Contains(body, `"field"`) {
		t.Errorf("201 characters must be refused with a field and a reason, got %d %s", code, body)
	}
	if code, _ := h.do("GET", "/api/nothing", "", nil); code != 404 {
		t.Errorf("unknown route must be 404, got %d", code)
	}
	h.wait()
}

func TestDetectionTimesFollowTheSpecification(t *testing.T) { // SwR-070
	if DefaultLoadTimeout != 10*time.Second || DefaultIdleTimeout != 15*time.Second || PingEvery != 5*time.Second {
		t.Fatal("not loaded after 10 s, closed after 15 s without a ping, ping every 5 s")
	}
	js, _ := os.ReadFile("../../web/app.js")
	if !strings.Contains(string(js), "setInterval(ping, 5000)") || !strings.Contains(string(js), "/api/ping") {
		t.Fatal("the page must ping every 5 seconds")
	}
}

func TestFirstQuestionIsFast(t *testing.T) { // SwR-064
	begin := time.Now()
	h := start(t, nil)
	h.login()
	code, body := h.do("GET", "/api/question", "", nil)
	if code != 200 || !strings.Contains(body, `"id":"q1"`) {
		t.Fatalf("%d %s", code, body)
	}
	if d := time.Since(begin); d > 2*time.Second {
		t.Errorf("the first question took %v, the limit is 2 s", d)
	}
	h.wait()
}
