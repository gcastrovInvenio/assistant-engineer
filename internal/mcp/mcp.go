// Package mcp is a very small MCP server on standard input and output. It has
// no tools. It only declares the claude/channel capability and, when the user
// sends a round on the question page, sends one fixed notice to the agent.
// It opens no port, reads nothing from the network and never copies an answer
// into the notice.
package mcp

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sync"
	"time"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

// PollEvery is how often the store is looked at.
var PollEvery = time.Second

const instructions = "This server only tells you when the user has sent a round of questions on the question page. When a notice arrives, run the command it names, read the answers and continue. The notice never contains the answers."

type msg struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
}

// Notice is the fixed text sent to the agent. Only the round number varies.
func Notice(n int) string {
	return fmt.Sprintf("round %d answered; run: answers --round %d", n, n)
}

// Serve answers the protocol on in/out and watches the project under dir
// (the project itself or a folder just above it) until in is closed.
func Serve(in io.Reader, out io.Writer, dir string) error {
	var mu sync.Mutex
	send := func(v any) {
		b, _ := json.Marshal(v)
		mu.Lock()
		defer mu.Unlock()
		_, _ = fmt.Fprintf(out, "%s\n", b)
	}
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		t := time.NewTicker(PollEvery)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				for _, n := range pending(dir) {
					send(map[string]any{"jsonrpc": "2.0", "method": "notifications/claude/channel",
						"params": map[string]any{"content": Notice(n), "meta": map[string]string{"round": fmt.Sprint(n)}}})
				}
			}
		}
	}()
	sc := bufio.NewScanner(in)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	for sc.Scan() {
		var m msg
		if json.Unmarshal(sc.Bytes(), &m) != nil || m.Method == "" {
			continue
		}
		if len(m.ID) == 0 { // a notification: nothing to answer
			continue
		}
		switch m.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(m.Params, &p)
			if p.ProtocolVersion == "" {
				p.ProtocolVersion = "2025-06-18"
			}
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{
				"protocolVersion": p.ProtocolVersion,
				"capabilities":    map[string]any{"experimental": map[string]any{"claude/channel": map[string]any{}}, "tools": map[string]any{}},
				"serverInfo":      map[string]any{"name": "assistantengineer", "version": "1"},
				"instructions":    instructions}})
		case "ping":
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{}})
		case "tools/list":
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "result": map[string]any{"tools": []any{}}})
		default:
			send(map[string]any{"jsonrpc": "2.0", "id": m.ID, "error": map[string]any{"code": -32601, "message": "method not found"}})
		}
	}
	return sc.Err()
}

// pending returns the rounds that were answered and not announced yet, and
// marks them announced so each one is announced once.
func pending(dir string) []int {
	var out []int
	for _, p := range state.FindProjects(dir) {
		st, _ := questions.Load(p.Dir)
		due := false
		for _, r := range st.Rounds {
			if r.Status == questions.Answered && r.NotifiedAt == "" {
				due = true
			}
		}
		if !due {
			continue
		}
		_, _ = questions.Mutate(p.Dir, func(s *questions.Store, _ *state.State) error {
			for i := range s.Rounds {
				if r := &s.Rounds[i]; r.Status == questions.Answered && r.NotifiedAt == "" {
					r.NotifiedAt = time.Now().UTC().Format(time.RFC3339)
					out = append(out, r.N)
				}
			}
			return nil
		})
	}
	return out
}
