// Package ui serves the local question page. It is the only package of the
// plugin that opens a port: 127.0.0.1 only, a port the system picks, and only
// while questions are open. See docs/adr/0017 and the security rules S1-S12.
package ui

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"assistantengineer/internal/form"
	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

const (
	maxBody    = 8 << 10 // largest request body the page may send
	IdleLimit  = 2 * time.Hour
	endGrace   = 30 * time.Second // time the page gets to show its last screen
	heartbeat  = 10 * time.Second
	headerName = "X-AE"
)

// Info is ui.json: how the agent and the hook find the running page.
type Info struct {
	Port      int    `json:"port"`
	PID       int    `json:"pid"`
	Heartbeat string `json:"heartbeat"`
	Link      string `json:"link"` // an unused one-time token for the link the agent shows
}

func InfoPath(project string) string { return filepath.Join(project, state.Dir, "ui.json") }

// ReadInfo returns the running page, or nil when none is alive.
func ReadInfo(project string) *Info {
	b, err := os.ReadFile(InfoPath(project))
	if err != nil {
		return nil
	}
	var i Info
	if json.Unmarshal(b, &i) != nil || i.Port == 0 {
		return nil
	}
	if t, err := time.Parse(time.RFC3339, i.Heartbeat); err != nil || time.Since(t) > 3*heartbeat {
		return nil
	}
	return &i
}

// Server is one local page for one project.
type Server struct {
	project string
	ln      net.Listener
	port    int

	mu       sync.Mutex
	tokens   map[string]bool // unused one-time tokens
	sessions []string
	link     string
	active   time.Time
	endedAt  time.Time

	Idle   time.Duration // after this long without activity the server stops
	NoOpen bool          // never start a browser
	srv    *http.Server
}

func random() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic(err) // no randomness, no safe token
	}
	return hex.EncodeToString(b)
}

// New listens on the loopback address and prepares the page. It writes ui.json.
func New(project string) (*Server, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &Server{project: project, ln: ln, port: ln.Addr().(*net.TCPAddr).Port, tokens: map[string]bool{}, active: time.Now(), Idle: IdleLimit}
	s.rotate()
	s.srv = &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8 << 10}
	return s, nil
}

func (s *Server) Port() int { return s.port }

// rotate makes a fresh link token so there is always one unused.
func (s *Server) rotate() {
	s.mu.Lock()
	if s.link != "" {
		delete(s.tokens, s.link)
	}
	s.link = random()
	s.tokens[s.link] = true
	s.mu.Unlock()
}

// OpenURL is the address the server opens in the browser by itself: it uses its
// own token, so it never takes the one the agent shows.
func (s *Server) OpenURL() string {
	t := random()
	s.mu.Lock()
	s.tokens[t] = true
	s.mu.Unlock()
	return fmt.Sprintf("http://127.0.0.1:%d/?t=%s", s.port, t)
}

func (s *Server) writeInfo() error {
	s.mu.Lock()
	i := Info{Port: s.port, PID: os.Getpid(), Heartbeat: time.Now().UTC().Format(time.RFC3339), Link: s.link}
	s.mu.Unlock()
	b, _ := json.Marshal(i)
	return writeAtomic(InfoPath(s.project), b, 0o600)
}

// Run serves until the page is finished, idle for too long, or Close is called.
func (s *Server) Run() error {
	if err := s.writeInfo(); err != nil {
		return err
	}
	defer os.Remove(InfoPath(s.project))
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(heartbeat)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				if s.shouldStop() {
					_ = s.srv.Close()
					return
				}
				_ = s.writeInfo()
			}
		}
	}()
	err := s.srv.Serve(s.ln)
	close(done)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *Server) Close() { _ = s.srv.Close() }

func (s *Server) touch() {
	s.mu.Lock()
	s.active = time.Now()
	s.mu.Unlock()
}

func (s *Server) shouldStop() bool {
	s.mu.Lock()
	idle := time.Since(s.active) > s.Idle
	s.mu.Unlock()
	if idle {
		return true
	}
	st, _ := questions.Load(s.project)
	if st.Done || st.UseChat {
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.endedAt.IsZero() {
			s.endedAt = time.Now()
		}
		return time.Since(s.endedAt) > endGrace
	}
	s.mu.Lock()
	s.endedAt = time.Time{}
	s.mu.Unlock()
	return false
}

// ---- requests ----

var assetTypes = map[string]string{"page.css": "text/css; charset=utf-8", "page.js": "text/javascript; charset=utf-8", "theme.js": "text/javascript; charset=utf-8"}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.page)
	mux.HandleFunc("GET /assets/{name}", s.asset)
	mux.HandleFunc("GET /api/state", s.api(s.getState))
	mux.HandleFunc("POST /api/answer", s.api(s.postAnswer))
	mux.HandleFunc("POST /api/submit", s.api(s.postSubmit))
	mux.HandleFunc("POST /api/theme", s.api(s.postTheme))
	return s.guard(mux)
}

// guard puts the headers on every response and refuses requests that are not
// for this server (wrong Host: DNS rebinding; wrong Origin: another page).
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		host := r.Host
		if host != fmt.Sprintf("127.0.0.1:%d", s.port) && host != fmt.Sprintf("localhost:%d", s.port) {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if o := r.Header.Get("Origin"); o != "" && o != "http://"+host {
			http.Error(w, "not found", http.StatusForbidden)
			return
		}
		if f := r.Header.Get("Sec-Fetch-Site"); f != "" && f != "same-origin" && f != "none" {
			http.Error(w, "not found", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authed(r *http.Request) bool {
	c, err := r.Cookie("ae")
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, v := range s.sessions {
		if subtle.ConstantTimeCompare([]byte(v), []byte(c.Value)) == 1 {
			return true
		}
	}
	return false
}

func (s *Server) page(w http.ResponseWriter, r *http.Request) {
	if t := r.URL.Query().Get("t"); t != "" {
		s.mu.Lock()
		ok, wasLink := s.tokens[t], t == s.link
		delete(s.tokens, t)
		var sess string
		if ok {
			sess = random()
			s.sessions = append(s.sessions, sess)
		}
		s.mu.Unlock()
		if !ok {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if wasLink {
			s.rotate()
			_ = s.writeInfo()
		}
		// Secure cannot be set: the page is plain http on 127.0.0.1.
		http.SetCookie(w, &http.Cookie{Name: "ae", Value: sess, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 7200}) //nolint:gosec // loopback http cannot use Secure
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if !s.authed(r) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	s.touch()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = fmt.Fprint(w, form.Shell(Texts(s.project)))
}

func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	ct, ok := assetTypes[r.PathValue("name")]
	if !ok || !s.authed(r) {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	b, err := form.Asset(r.PathValue("name"))
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", ct)
	if r.PathValue("name") == "theme.js" { // the theme chosen before, kept in the project: each run has a new port, so the browser remembers nothing
		if t := LoadConfig(s.project).Theme; t == "light" || t == "dark" {
			b = append([]byte("window.AE_THEME = \""+t+"\";\n"), b...)
		}
	}
	_, _ = w.Write(b)
}

type result struct {
	status int
	body   any
}

// api wraps the JSON routes: session cookie, custom header, size limit.
func (s *Server) api(fn func(*http.Request) result) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authed(r) || r.Header.Get(headerName) != "1" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		if r.Method == http.MethodPost {
			if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
				http.Error(w, "bad request", http.StatusUnsupportedMediaType)
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
		}
		s.touch()
		res := fn(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(res.status)
		_ = json.NewEncoder(w).Encode(res.body)
	}
}

func decode(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func bad(msg string) result {
	return result{http.StatusBadRequest, map[string]any{"ok": false, "error": msg}}
}

func (s *Server) getState(r *http.Request) result {
	st, _ := questions.Load(s.project)
	switch {
	case st.Done:
		return result{200, map[string]any{"state": "done"}}
	case st.UseChat:
		return result{200, map[string]any{"state": "use_chat"}}
	}
	cur := st.Current()
	if cur == nil || cur.Status != questions.Published {
		return result{200, map[string]any{"state": "wait"}}
	}
	sv, err := state.Load(s.project)
	if err != nil {
		return result{200, map[string]any{"state": "wait"}}
	}
	saved := map[string]any{}
	for _, q := range cur.Live() {
		if _, a := sv.FindAnswer(q.ID); a != nil {
			if a.Source == state.SourceDelegated && a.Value == nil {
				saved[q.ID] = map[string]bool{"delegate": true}
			} else {
				saved[q.ID] = a.Value
			}
		}
	}
	t := Texts(s.project)
	return result{200, map[string]any{"state": "form", "round": cur.N, "title": cur.Title, "html": form.Questions(cur.Live(), t), "answers": saved}}
}

func (s *Server) postAnswer(r *http.Request) result {
	var in struct {
		Round int             `json:"round"`
		ID    string          `json:"id"`
		Value json.RawMessage `json:"value"`
	}
	if err := decode(r, &in); err != nil {
		return bad("invalid request")
	}
	var msg string
	_, err := questions.Mutate(s.project, func(st *questions.Store, sv *state.State) error {
		cur := st.Current()
		if cur == nil || cur.Status != questions.Published || cur.N != in.Round {
			msg = "this round is not open"
			return errors.New(msg)
		}
		var q *state.Question
		for _, x := range cur.Live() {
			if x.ID == in.ID {
				c := x
				q = &c
			}
		}
		if q == nil {
			msg = "unknown question"
			return errors.New(msg)
		}
		a := state.Answer{ID: q.ID, Phase: q.Phase, Question: q.Text, Type: q.Type, Source: state.SourceUser, Via: state.ViaUI, Followup: q.Followup}
		var d struct {
			Delegate bool `json:"delegate"`
		}
		if q.Type == "single" && json.Unmarshal(in.Value, &d) == nil && d.Delegate {
			a.Source, a.Value = state.SourceDelegated, nil
		} else {
			v, err := state.ParseValue(q, in.Value)
			if err != nil {
				msg = err.Error()
				return err
			}
			a.Value = v
		}
		sv.SetAnswer(a)
		return nil
	})
	if err != nil {
		if msg == "" {
			msg = "could not save"
		}
		return bad(msg)
	}
	return result{200, map[string]any{"ok": true}}
}

func (s *Server) postSubmit(r *http.Request) result {
	var in struct {
		Round int `json:"round"`
	}
	if err := decode(r, &in); err != nil {
		return bad("invalid request")
	}
	var missing []string
	_, err := questions.Mutate(s.project, func(st *questions.Store, sv *state.State) error {
		cur := st.Current()
		if cur == nil || cur.Status != questions.Published || cur.N != in.Round {
			return errors.New("this round is not open")
		}
		for _, q := range cur.Live() {
			if _, a := sv.FindAnswer(q.ID); a == nil {
				missing = append(missing, q.ID)
			}
		}
		if len(missing) > 0 {
			return errors.New("missing answers")
		}
		cur.Status, cur.EndedAt = questions.Answered, time.Now().UTC().Format(time.RFC3339)
		return nil
	})
	if err != nil {
		return result{http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error(), "missing": missing}}
	}
	return result{200, map[string]any{"ok": true}}
}

func (s *Server) postTheme(r *http.Request) result {
	var in struct {
		Theme string `json:"theme"`
	}
	if err := decode(r, &in); err != nil || SetTheme(s.project, in.Theme) != nil {
		return bad("invalid theme")
	}
	return result{200, map[string]any{"ok": true}}
}
