// Package ui serves the local web interface (StR-24 to StR-27, StR-33).
//
// Security model (ADR-0004): the server listens only on 127.0.0.1 on a random
// port; every request must carry the session code (a cookie set from a
// one-time link); the Host and Origin headers are checked against the exact
// address; pages are served with a strict content security policy; nothing is
// ever fetched from or sent to another machine.
package ui

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"assistantengineer"
	"assistantengineer/internal/board"
	"assistantengineer/internal/diagram"
	"assistantengineer/internal/reqdoc"
	"assistantengineer/internal/security"
	"assistantengineer/internal/state"
)

// ErrAnswerTooLong is returned for a short answer of more than 200 characters.
var ErrAnswerTooLong = errors.New("answer-too-long: keep it short (200 characters at most)")

// Detection times of SwR-070: the page pings every 5 seconds (see web/app.js);
// without a first ping in 10 seconds it never loaded, and without a ping for
// 15 seconds it was closed.
const (
	DefaultLoadTimeout = 10 * time.Second
	DefaultIdleTimeout = 15 * time.Second
	PingEvery          = 5 * time.Second
)

// Outcomes reported to the agent.
const (
	Complete     = "complete"
	Closed       = "closed"
	NotLoaded    = "not-loaded"
	SwitchToChat = "switch-to-chat"
	Timeout      = "timeout"
)

type Options struct {
	Project     string
	Mode        string // ask | show
	Phase       string
	Title       string
	Labels      map[string]string
	Questions   []state.Question // the ones still to answer
	Total       int              // all questions in this batch, answered or not
	NoOpen      bool
	LoadTimeout time.Duration     // how long to wait for the page to be opened
	IdleTimeout time.Duration     // how long without a heartbeat means "closed"
	Timeout     time.Duration     // overall limit
	Notice      io.Writer         // where the one-time link is printed when the browser cannot be opened
	OnListen    func(link string) // receives the one-time link (tests; the CLI prints it only when the browser cannot be opened)
}

type Outcome struct {
	Status    string   `json:"status"`
	Answered  []string `json:"answered"`
	Remaining []string `json:"remaining"`
	Opened    bool     `json:"browserOpened"`
	Message   string   `json:"message,omitempty"`
}

type server struct {
	opt    Options
	token  string
	addr   string
	mu     sync.Mutex
	loaded bool
	beat   time.Time
	done   chan string
	diag   map[string]string // question id -> svg data url
}

// Run serves the interface until the user finishes, leaves or something fails.
func Run(ctx context.Context, opt Options) (*Outcome, error) {
	if opt.LoadTimeout == 0 {
		opt.LoadTimeout = DefaultLoadTimeout
	}
	if opt.IdleTimeout == 0 {
		opt.IdleTimeout = DefaultIdleTimeout
	}
	if opt.Timeout == 0 {
		opt.Timeout = 2 * time.Hour
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0") // loopback only: never reachable from other machines
	if err != nil {
		return nil, fmt.Errorf("cannot start the local interface: %w", err)
	}
	tok := make([]byte, 32) // 256 bits (SwR-052)
	if _, err := rand.Read(tok); err != nil {
		return nil, err
	}
	s := &server{opt: opt, token: hex.EncodeToString(tok), addr: ln.Addr().String(), done: make(chan string, 1), diag: map[string]string{}}
	for _, q := range opt.Questions {
		if q.Diagram != "" {
			if r, err := diagram.Render(q.Diagram); err == nil {
				s.diag[q.ID] = "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString(r.SVG)
			}
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.static)
	mux.HandleFunc("/api/session", s.guard(s.session, false))
	mux.HandleFunc("/api/answer", s.guard(s.answer, true))
	mux.HandleFunc("/api/finish", s.guard(s.finish, true))
	mux.HandleFunc("/api/question", s.guard(s.currentQuestion, false))
	mux.HandleFunc("/api/mode", s.guard(s.mode, true))
	mux.HandleFunc("/api/ping", s.guard(s.heartbeat, true))
	mux.HandleFunc("/api/diagram/", s.guard(s.diagramFile, false))
	mux.HandleFunc("/api/bye", s.guard(s.bye, false))
	mux.HandleFunc("/api/board", s.guard(s.boardJSON, false))
	mux.HandleFunc("/api/report", s.guard(s.securityJSON, false))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second, MaxHeaderBytes: 16 << 10}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(c)
	}()

	link := "http://" + s.addr + "/?t=" + s.token
	if opt.OnListen != nil {
		opt.OnListen(link)
	}
	out := &Outcome{}
	if !opt.NoOpen && os.Getenv("AE_NO_OPEN") == "" {
		out.Opened = openBrowser(link) == nil
	}
	if !out.Opened && opt.Notice != nil {
		fmt.Fprintf(opt.Notice, "Open this link in your browser (it only works on this computer, once):\n%s\n", link)
	}
	start := time.Now()
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	status := ""
	for status == "" {
		select {
		case status = <-s.done:
		case <-ctx.Done():
			status = Closed
		case <-tick.C:
			s.mu.Lock()
			loaded, beat := s.loaded, s.beat
			s.mu.Unlock()
			switch {
			case !loaded && time.Since(start) > opt.LoadTimeout:
				status = NotLoaded
			case loaded && time.Since(beat) > opt.IdleTimeout:
				status = Closed
			case time.Since(start) > opt.Timeout:
				status = Timeout
			}
		}
	}
	out.Status = status
	if st, err := state.Load(opt.Project); err == nil {
		for _, q := range opt.Questions {
			if _, a := st.FindAnswer(q.ID); a != nil {
				out.Answered = append(out.Answered, q.ID)
			} else {
				out.Remaining = append(out.Remaining, q.ID)
			}
		}
	}
	switch status {
	case Closed:
		if opt.Mode == "ask" && len(out.Remaining) > 0 {
			out.Message = "The interface was closed before every question was answered. Answers given so far are saved. Offer to continue in the interface or in the chat."
		}
	case NotLoaded:
		out.Message = "The page was never opened. Tell the user in plain words and offer to answer in the chat."
	}
	return out, nil
}

// ---- request protection ----

func (s *server) allowedHost(h string) bool {
	_, port, err := net.SplitHostPort(s.addr)
	if err != nil {
		return false
	}
	return h == "127.0.0.1:"+port || h == "localhost:"+port
}

func (s *server) hasSession(r *http.Request) bool {
	if c, err := r.Cookie("ae_session"); err == nil && subtle.ConstantTimeCompare([]byte(c.Value), []byte(s.token)) == 1 {
		return true
	}
	return false
}

func secureHeaders(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
}

// guard wraps a handler with the host, session, origin and header checks.
func (s *server) guard(next http.HandlerFunc, mutating bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		secureHeaders(w)
		if !s.allowedHost(r.Host) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if !s.hasSession(r) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+r.Host {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		if mutating {
			if r.Method != http.MethodPost || r.Header.Get("X-AE") != "1" {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
		next(w, r)
	}
}

func (s *server) static(w http.ResponseWriter, r *http.Request) {
	secureHeaders(w)
	if !s.allowedHost(r.Host) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	// one-time link: exchange the code for a cookie, then hide it from the address bar
	if t := r.URL.Query().Get("t"); t != "" && r.URL.Path == "/" {
		if subtle.ConstantTimeCompare([]byte(t), []byte(s.token)) != 1 {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		http.SetCookie(w, &http.Cookie{Name: "ae_session", Value: s.token, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode})
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	if !s.hasSession(r) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	name := r.URL.Path
	if name == "/" {
		name = "/index.html"
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	sub, _ := fs.Sub(assistantengineer.Web, "web")
	b, err := fs.ReadFile(sub, name[1:])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case hasSuffix(name, ".html"):
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		s.mu.Lock()
		s.loaded, s.beat = true, time.Now()
		s.mu.Unlock()
	case hasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case hasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	}
	_, _ = w.Write(b)
}

func hasSuffix(s, suf string) bool { return len(s) >= len(suf) && s[len(s)-len(suf):] == suf }

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// ---- API ----

type sessionJSON struct {
	Mode      string            `json:"mode"`
	Phase     string            `json:"phase"`
	Title     string            `json:"title"`
	Project   string            `json:"project"`
	Labels    map[string]string `json:"labels"`
	Security  map[string]any    `json:"security,omitempty"`
	Questions []questionJSON    `json:"questions"`
	Total     int               `json:"total"`
	Budget    int               `json:"budget"`
	Asked     int               `json:"asked"`
}

type questionJSON struct {
	state.Question
	DiagramImg string `json:"diagramImg,omitempty"`
	Answer     any    `json:"answer,omitempty"`
	Answered   bool   `json:"answered"`
	Delegated  bool   `json:"delegated,omitempty"`
}

func (s *server) session(w http.ResponseWriter, r *http.Request) {
	st, err := state.Load(s.opt.Project)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	labels, secOverlay := LoadOverlay(s.opt.Project)
	for k, v := range s.opt.Labels {
		labels[k] = v
	}
	out := sessionJSON{Mode: s.opt.Mode, Phase: s.opt.Phase, Title: s.opt.Title, Project: st.Project, Labels: labels, Total: s.opt.Total,
		Budget: state.Budget(st.Size), Asked: st.Asked(s.opt.Phase)}
	if secOverlay != nil {
		out.Security = secOverlay
	}
	for _, q := range s.opt.Questions {
		qj := questionJSON{Question: q, DiagramImg: s.diag[q.ID]}
		if _, a := st.FindAnswer(q.ID); a != nil {
			qj.Answered, qj.Answer, qj.Delegated = true, a.Value, a.Source == state.SourceDelegated
		}
		out.Questions = append(out.Questions, qj)
	}
	writeJSON(w, 200, out)
}

type answerReq struct {
	ID       string          `json:"id"`
	Value    json.RawMessage `json:"value"`
	Delegate bool            `json:"delegate"`
}

func (s *server) question(id string) *state.Question {
	for i := range s.opt.Questions {
		if s.opt.Questions[i].ID == id {
			return &s.opt.Questions[i]
		}
	}
	return nil
}

func (s *server) answer(w http.ResponseWriter, r *http.Request) {
	if s.opt.Mode != "ask" {
		writeJSON(w, 400, map[string]string{"error": "not asking"})
		return
	}
	var req answerReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, 400, map[string]string{"error": "the body is not valid", "field": "body", "reason": "invalid-body"})
		return
	}
	q := s.question(req.ID)
	if q == nil {
		writeJSON(w, 404, map[string]string{"error": "unknown question"})
		return
	}
	a := state.Answer{ID: q.ID, Phase: s.opt.Phase, Question: q.Text, Type: q.Type, Via: state.ModeUI, Source: state.SourceUser}
	if req.Delegate {
		a.Source, a.Value = state.SourceDelegated, nil
	} else {
		v, err := ParseValue(q, req.Value)
		if err != nil {
			reason := "invalid-value"
			if errors.Is(err, ErrAnswerTooLong) {
				reason = "answer-too-long"
			}
			writeJSON(w, 400, map[string]string{"error": err.Error(), "field": "value", "reason": reason})
			return
		}
		a.Value = v
	}
	if q.Type == "assumption" && !req.Delegate {
		a.Source = state.SourceAssumption
	}
	if _, err := state.Update(s.opt.Project, func(st *state.State) error { st.SetAnswer(a); return nil }); err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"saved": true})
}

func (s *server) finish(w http.ResponseWriter, r *http.Request) {
	st, err := state.Load(s.opt.Project)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	var missing []string
	for _, q := range s.opt.Questions {
		if _, a := st.FindAnswer(q.ID); a == nil && (q.Required || q.Type != "short") {
			missing = append(missing, q.ID)
		}
	}
	if len(missing) > 0 {
		writeJSON(w, 400, map[string]any{"error": "unanswered", "missing": missing})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	s.signal(Complete)
}

// mode switches the channel: {"mode":"chat"} saves what exists, closes the
// interface and lets the agent continue in the chat (SwR-072).
func (s *server) mode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Mode != state.ModeChat {
		writeJSON(w, 400, map[string]string{"error": "mode must be chat", "field": "mode", "reason": "invalid-mode"})
		return
	}
	_, err := state.Update(s.opt.Project, func(st *state.State) error { st.Mode = state.ModeChat; return nil })
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
	s.signal(SwitchToChat)
}

func (s *server) heartbeat(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	s.beat = time.Now()
	s.mu.Unlock()
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// bye is sent when the tab is closed or reloaded. It only shortens the grace
// period: a reloaded page sends a heartbeat again right away.
func (s *server) bye(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	if g := time.Now().Add(-s.opt.IdleTimeout + 2500*time.Millisecond); g.After(s.beat) {
		s.beat = g
	}
	s.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) signal(status string) {
	select {
	case s.done <- status:
	default:
	}
}

func (s *server) boardJSON(w http.ResponseWriter, r *http.Request) {
	set, err := reqdoc.Load(s.opt.Project, nil)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	res, err := board.LoadResults(s.opt.Project)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, board.Build(set, res))
}

func (s *server) securityJSON(w http.ResponseWriter, r *http.Request) {
	st, _ := state.Load(s.opt.Project)
	rep := security.Scan(s.opt.Project, st)
	_, overlay := LoadOverlay(s.opt.Project)
	if m, ok := overlay["items"].(map[string]any); ok {
		for i, it := range rep.Items {
			if o, ok := m[it.ID].(map[string]any); ok {
				if t, ok := o["title"].(string); ok && t != "" {
					rep.Items[i].Title = t
				}
				if t, ok := o["plain"].(string); ok && t != "" {
					rep.Items[i].Plain = t
				}
				if t, ok := o["note"].(string); ok && t != "" {
					rep.Items[i].Note = t
				}
			}
		}
	}
	writeJSON(w, 200, rep)
}

// ---- value checks ----

// ParseValue validates an answer against its question type (StR-04).
func ParseValue(q *state.Question, raw json.RawMessage) (any, error) {
	switch q.Type {
	case "single":
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, errors.New("pick one option")
		}
		for _, o := range q.Options {
			if o.Value == v {
				return v, nil
			}
		}
		return nil, errors.New("that option does not exist")
	case "multi":
		var v []string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, errors.New("pick the options")
		}
		for _, x := range v {
			ok := false
			for _, o := range q.Options {
				ok = ok || o.Value == x
			}
			if !ok {
				return nil, errors.New("an option does not exist")
			}
		}
		return v, nil
	case "scale":
		var v int
		if err := json.Unmarshal(raw, &v); err != nil || v < q.Min || v > q.Max {
			return nil, fmt.Errorf("pick a number from %d to %d", q.Min, q.Max)
		}
		return v, nil
	case "points":
		var v map[string]int
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, errors.New("spread the points")
		}
		sum := 0
		for k, n := range v {
			ok := false
			for _, o := range q.Options {
				ok = ok || o.Value == k
			}
			if !ok || n < 0 {
				return nil, errors.New("invalid points")
			}
			sum += n
		}
		if sum != q.Points {
			return nil, fmt.Errorf("use exactly %d points", q.Points)
		}
		return v, nil
	case "short":
		var v string
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, errors.New("write a short answer")
		}
		if len([]rune(v)) > state.MaxShortAnswer {
			return nil, ErrAnswerTooLong
		}
		return v, nil
	case "assumption":
		var v struct {
			Approved   bool   `json:"approved"`
			Correction string `json:"correction"`
		}
		if err := json.Unmarshal(raw, &v); err != nil {
			return nil, errors.New("approve or correct")
		}
		if !v.Approved && v.Correction == "" {
			return nil, errors.New("write the correction")
		}
		if len([]rune(v.Correction)) > state.MaxShortAnswer {
			return nil, ErrAnswerTooLong
		}
		return v, nil
	}
	return nil, errors.New("unknown question type")
}

// ---- overlay with the user's language ----

// LoadOverlay reads .assistantengineer/i18n.json: the agent writes the fixed
// texts of the interface in the user's language there (the plugin itself only
// contains English).
func LoadOverlay(project string) (map[string]string, map[string]any) {
	labels := map[string]string{}
	var f struct {
		Labels   map[string]string `json:"labels"`
		Security map[string]any    `json:"security"`
	}
	if b, err := os.ReadFile(project + "/" + state.Dir + "/i18n.json"); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	for k, v := range f.Labels {
		labels[k] = v
	}
	var sec map[string]any
	if f.Security != nil {
		sec = map[string]any{"items": f.Security}
	}
	return labels, sec
}

// ---- opening the browser ----

func openBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	case "windows":
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	cmd.Stdout, cmd.Stderr = nil, nil
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}

// currentQuestion answers GET /api/question: the first unanswered question and
// the progress, so the page shows one question at a time (SwR-068).
func (s *server) currentQuestion(w http.ResponseWriter, r *http.Request) {
	st, err := state.Load(s.opt.Project)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": "the progress could not be read"})
		return
	}
	answered := 0
	for _, q := range s.opt.Questions {
		if _, a := st.FindAnswer(q.ID); a != nil {
			answered++
			continue
		}
		qj := questionJSON{Question: q, DiagramImg: s.diag[q.ID]}
		writeJSON(w, 200, map[string]any{"question": qj, "number": answered + 1, "total": len(s.opt.Questions), "answered": answered,
			"budget": state.Budget(st.Size), "remaining": st.Remaining(s.opt.Phase)})
		return
	}
	writeJSON(w, 200, map[string]any{"question": nil, "number": answered, "total": len(s.opt.Questions), "answered": answered})
}

var diagramName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}\.svg$`)

// diagramFile serves requirements/diagrams/<name>.svg of the project.
func (s *server) diagramFile(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/diagram/")
	if !diagramName.MatchString(name) {
		writeJSON(w, 404, map[string]string{"error": "no such diagram"})
		return
	}
	b, err := os.ReadFile(filepath.Join(s.opt.Project, "requirements", "diagrams", name))
	if err != nil {
		writeJSON(w, 404, map[string]string{"error": "no such diagram"})
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write(b)
}
