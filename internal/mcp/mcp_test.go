package mcp

import (
	"bufio"
	"encoding/json"
	"io"
	"strings"
	"testing"
	"time"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

// reader turns the server output into a channel, so no line is lost between reads.
func reader(r io.Reader) chan map[string]any {
	ch := make(chan map[string]any, 16)
	go func() {
		sc := bufio.NewScanner(r)
		for sc.Scan() {
			var m map[string]any
			if json.Unmarshal(sc.Bytes(), &m) == nil {
				ch <- m
			}
		}
		close(ch)
	}()
	return ch
}

func take(t *testing.T, ch chan map[string]any, n int) []map[string]any {
	t.Helper()
	var out []map[string]any
	for len(out) < n {
		select {
		case m, ok := <-ch:
			if !ok {
				t.Fatalf("the server stopped after %d messages", len(out))
			}
			out = append(out, m)
		case <-time.After(3 * time.Second):
			t.Fatalf("expected %d messages, got %d", n, len(out))
		}
	}
	return out
}

// SwR-108: the channel server declares the capability, has no tools and sends one fixed notice per answered round.
func TestChannelNoticeIsFixedAndSentOnce(t *testing.T) {
	PollEvery = 20 * time.Millisecond
	dir := t.TempDir()
	if _, err := state.Init(dir); err != nil {
		t.Fatal(err)
	}
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	ch := reader(outR)
	go Serve(inR, outW, dir)
	io.WriteString(inW, `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18"}}`+"\n")
	io.WriteString(inW, `{"jsonrpc":"2.0","method":"notifications/initialized"}`+"\n")
	io.WriteString(inW, `{"jsonrpc":"2.0","id":2,"method":"tools/list"}`+"\n")
	io.WriteString(inW, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"x"}}`+"\n")
	got := take(t, ch, 3)
	caps := got[0]["result"].(map[string]any)["capabilities"].(map[string]any)["experimental"].(map[string]any)
	if _, ok := caps["claude/channel"]; !ok {
		t.Fatalf("the channel capability is declared: %v", got[0])
	}
	if tools := got[1]["result"].(map[string]any)["tools"].([]any); len(tools) != 0 {
		t.Fatalf("no tools: %v", tools)
	}
	if got[2]["error"] == nil {
		t.Fatal("anything else is refused")
	}

	b, _ := questions.Parse("? brs-name short | Secret question?\ncrucial: x\n")
	questions.Mutate(dir, func(st *questions.Store, sv *state.State) error {
		st.Rounds = append(st.Rounds, questions.Round{N: 1, Phase: "brs", Status: questions.Answered, Questions: b.Questions})
		sv.SetAnswer(state.Answer{ID: "brs-name", Phase: "brs", Value: "TOP-SECRET-ANSWER", Source: state.SourceUser})
		return nil
	})
	n := take(t, ch, 1)[0]
	p := n["params"].(map[string]any)
	if n["method"] != "notifications/claude/channel" || p["content"] != "round 1 answered; run: answers --round 1" {
		t.Fatalf("the notice is fixed text: %v", n)
	}
	raw, _ := json.Marshal(n)
	if strings.Contains(string(raw), "SECRET") {
		t.Fatal("the notice never carries an answer")
	}
	// announced once: the next message, if any, must not be a second notice
	store, _ := questions.Load(dir)
	if store.Round(1).NotifiedAt == "" {
		t.Fatal("the round is marked as announced")
	}
	select {
	case m := <-ch:
		t.Fatalf("a round is announced once: %v", m)
	case <-time.After(150 * time.Millisecond):
	}
	inW.Close()
}
