package cli

import (
	"fmt"
	"strconv"
	"strings"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

// maxAttempts is how many times in a row a round may be refused before the
// agent moves the rest of the questions to the chat.
const maxAttempts = 3

// UI is how the commands reach the local page. The `internal/ui` package fills
// it in at start-up; it stays nil in builds without the page, and then every
// round is asked in the chat.
var UI interface {
	// Ensure makes sure the page server runs for the project and returns the
	// link to show the user.
	Ensure(project string) (url string, err error)
	// Stop asks the server to close its page and exit.
	Stop(project string)
}

func cmdQuestions(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: questions add|list|show|update|archive|publish|done|repair")
	}
	switch args[0] {
	case "add":
		return qAdd(a, args[1:])
	case "list":
		return qList(a, args[1:])
	case "show":
		return qShow(a, args[1:])
	case "update":
		return qUpdate(a, args[1:])
	case "archive":
		return qArchive(a, args[1:])
	case "publish":
		return qPublish(a, args[1:])
	case "done":
		return qDone(a, args[1:])
	case "repair":
		rep, err := questions.RepairNow(a.Project)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true, "repaired": rep}, 0, nil
	}
	return nil, 0, usage("usage: questions add|list|show|update|archive|publish|done|repair")
}

// problemsRefusal turns parse problems into one refusal that carries all of
// them. The reason is the first problem's, so the agent can act on it.
func problemsRefusal(ps []questions.Problem, attempt int) error {
	reason := "invalid-question"
	if len(ps) > 0 && ps[0].Reason != "" {
		reason = ps[0].Reason
	}
	fix := "Fix every problem listed and send the whole round again with `questions add`. The user must not see any of this."
	if attempt >= maxAttempts {
		fix = "This round failed " + strconv.Itoa(attempt) + " times. Run `questions done --chat`, tell the user in one calm sentence that you will continue here in the chat, and ask the questions in the chat as a form."
	}
	return refuse(reason, "the round was not saved: %d problem(s)", len(ps)).with("problems", ps).with("attempt", attempt).fix(fix)
}

func qAdd(a *App, args []string) (any, int, error) {
	fs := newFlags("questions add")
	file := fs.String("file", "-", "the round in the compact format, or - for standard input")
	phase := fs.String("phase", "", "phase (default: the one in the text, then the current one)")
	followup := fs.Bool("followup", false, "a follow-up round (clarifications): it does not count against the question limit")
	publish := fs.Bool("publish", false, "publish the round right away")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	b, err := a.readFileOrStdin(*file)
	if err != nil {
		return nil, 0, err
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	batch, probs := questions.Parse(string(b))
	ph := *phase
	if ph == "" {
		ph = batch.Phase
	}
	if len(probs) == 0 {
		probs = duplicateIDs(batch.Questions)
	}
	if len(probs) > 0 {
		n := 0
		_, _ = questions.Mutate(a.Project, func(st *questions.Store, _ *state.State) error {
			st.Failures++
			n = st.Failures
			return nil
		})
		return nil, 0, problemsRefusal(probs, n)
	}
	queue, assumed, info, err := planRound(s, ph, batch.Questions, *followup)
	if err != nil {
		return nil, 0, err
	}
	if ph == "" {
		ph = s.Phase
	}
	var round int
	if _, err := questions.Mutate(a.Project, func(st *questions.Store, s *state.State) error {
		if d := st.Draft(); d != nil {
			d.Status = questions.Archived // a new draft replaces the old one
		}
		for _, x := range assumed {
			s.SetAnswer(x)
		}
		round = len(st.Rounds) + 1
		st.Rounds = append(st.Rounds, questions.Round{N: round, Phase: ph, Title: batch.Title, Followup: *followup,
			Status: questions.Draft, Questions: queue, CreatedAt: nowSeconds()})
		st.Failures = 0
		st.Done, st.UseChat = false, false
		return nil
	}); err != nil {
		return nil, 0, err
	}
	s, _ = state.Load(a.Project)
	out := map[string]any{"ok": true, "round": round, "queued": len(queue), "remainingBudget": s.Remaining(ph)}
	if len(info.Assumed) > 0 {
		return nil, 0, refuse("limit-reached", "The question limit of %s (%d) is reached. The extra questions were saved as assumptions the user can correct; only the ones that were queued will be shown.", ph, state.Budget(s.Size)).
			with("round", round).with("queued", info.Queued).with("savedAsAssumptions", info.Assumed).
			fix("Publish the round with `questions publish`. Tell the user in plain words the doubts you kept as assumptions and confirm each one with a form question before writing the document.")
	}
	if *publish {
		return qPublish(a, nil)
	}
	return out, 0, nil
}

func duplicateIDs(qs []state.Question) []questions.Problem {
	seen := map[string]bool{}
	var out []questions.Problem
	for _, q := range qs {
		if seen[q.ID] {
			out = append(out, questions.Problem{ID: q.ID, Reason: "invalid-question", Msg: "question id " + q.ID + " appears twice", Fix: "Give every question its own id."})
		}
		seen[q.ID] = true
	}
	return out
}

func statusOf(q state.Question, r *questions.Round, s *state.State) string {
	for _, id := range r.Archived {
		if id == q.ID {
			return "archived"
		}
	}
	if r.Status == questions.Archived {
		return "archived"
	}
	if _, ans := s.FindAnswer(q.ID); ans != nil && r.Status != questions.Draft {
		return "answered"
	}
	return r.Status
}

func qList(a *App, args []string) (any, int, error) {
	fs := newFlags("questions list")
	round := fs.Int("round", 0, "only this round")
	status := fs.String("status", "", "only this status")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	st, rep := questions.Open(a.Project, s.QuestionsSum)
	var lines []string
	for _, r := range st.Rounds {
		if *round != 0 && r.N != *round {
			continue
		}
		for _, q := range r.Questions {
			sx := statusOf(q, &r, s)
			if *status == "" || *status == sx {
				lines = append(lines, fmt.Sprintf("%s %s %s round=%d", q.ID, q.Type, sx, r.N))
			}
		}
	}
	out := map[string]any{"questions": lines}
	if rep != nil {
		out["repaired"] = rep
	}
	return out, 0, nil
}

func qShow(a *App, args []string) (any, int, error) {
	if len(args) != 1 {
		return nil, 0, usage("usage: questions show <id>")
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	st, _ := questions.Open(a.Project, s.QuestionsSum)
	q, r := st.Find(args[0])
	if q == nil {
		return nil, 0, refuse("unknown-question", "There is no question %s.", args[0]).fix("List the ids with `questions list`.")
	}
	return map[string]any{"question": q, "round": r.N, "status": statusOf(*q, r, s)}, 0, nil
}

func qUpdate(a *App, args []string) (any, int, error) {
	fs := newFlags("questions update")
	file := fs.String("file", "-", "the question in the compact format, or - for standard input")
	pos, err := parseFlags(fs, args)
	if err != nil {
		return nil, 0, err
	}
	if len(pos) != 1 {
		return nil, 0, usage("usage: questions update <id> [--file F]")
	}
	b, err := a.readFileOrStdin(*file)
	if err != nil {
		return nil, 0, err
	}
	batch, probs := questions.Parse(string(b))
	if len(probs) == 0 && (len(batch.Questions) != 1 || batch.Questions[0].ID != pos[0]) {
		probs = []questions.Problem{{ID: pos[0], Reason: "invalid-question", Msg: "send exactly one question, with the same id", Fix: "Send only the question " + pos[0] + "."}}
	}
	if len(probs) > 0 {
		return nil, 0, problemsRefusal(probs, 0)
	}
	_, err = questions.Mutate(a.Project, func(st *questions.Store, _ *state.State) error {
		q, r := st.Find(pos[0])
		if q == nil {
			return refuse("unknown-question", "There is no question %s.", pos[0]).fix("List the ids with `questions list`.")
		}
		if r.Status != questions.Draft {
			return refuse("question-published", "Question %s is already shown to the user and cannot be changed.", pos[0]).
				fix("Archive it with `questions archive` and add a new question with another id in a follow-up round.")
		}
		nq := batch.Questions[0]
		nq.Phase, nq.Followup = r.Phase, r.Followup
		*q = nq
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"ok": true, "updated": pos[0]}, 0, nil
}

func qArchive(a *App, args []string) (any, int, error) {
	if len(args) != 1 {
		return nil, 0, usage("usage: questions archive <id>")
	}
	_, err := questions.Mutate(a.Project, func(st *questions.Store, _ *state.State) error {
		q, r := st.Find(args[0])
		if q == nil {
			return refuse("unknown-question", "There is no question %s.", args[0]).fix("List the ids with `questions list`.")
		}
		for _, id := range r.Archived {
			if id == args[0] {
				return nil
			}
		}
		r.Archived = append(r.Archived, args[0])
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"ok": true, "archived": args[0]}, 0, nil
}

func qPublish(a *App, args []string) (any, int, error) {
	var round int
	var count int
	_, err := questions.Mutate(a.Project, func(st *questions.Store, s *state.State) error {
		d := st.Draft()
		if d == nil {
			return refuse("no-draft", "There is no round ready to publish.").fix("Create it first with `questions add`.")
		}
		if c := st.Current(); c != nil {
			switch {
			case c.Status == questions.Published && c.Shown:
				return refuse("round-open", "Round %d is still open: the user has not sent it.", c.N).
					fix("Do not publish another round yet. The user is answering; you will be told when they finish.")
			case c.Status == questions.Answered:
				return refuse("round-unread", "Round %d was answered and you have not read it.", c.N).
					fix("Run `answers --round " + strconv.Itoa(c.N) + "` first, then publish the next round.")
			case c.Status == questions.Published:
				c.Status = questions.Archived // a round asked in the chat is replaced by the next one
			}
		}
		d.Status = questions.Published
		d.StartedAt = nowSeconds()
		live := d.Live()
		round, count = d.N, len(live)
		s.Queue = live // the chat form (`next`, `answer set`) works on the same round
		st.Done, st.UseChat = false, false
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	out := map[string]any{"ok": true, "round": round, "published": count}
	if UI == nil || a.NoUI {
		out["ui"] = "unavailable"
		out["say"] = "Ask these questions in the chat as a form (`next`)."
		return out, 0, nil
	}
	url, err := UI.Ensure(a.Project)
	if err != nil {
		out["ui"] = "unavailable"
		out["say"] = "The page could not start. Ask these questions in the chat as a form (`next`) and do not mention the page."
		return out, 0, nil
	}
	_, _ = questions.Mutate(a.Project, func(st *questions.Store, _ *state.State) error {
		if r := st.Round(round); r != nil {
			r.Shown = true
		}
		return nil
	})
	out["ui"] = "ready"
	out["url"] = url
	out["say"] = "Tell the user only: the link to the page (" + url + ") and, in Codex, the sentence the page texts call chatTypeDone. Then end your turn; do not wait or ask anything else."
	return out, 0, nil
}

func qDone(a *App, args []string) (any, int, error) {
	fs := newFlags("questions done")
	chat := fs.Bool("chat", false, "the rest of the questions go in the chat")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	_, err := questions.Mutate(a.Project, func(st *questions.Store, _ *state.State) error {
		st.Done, st.UseChat = !*chat, *chat
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	if UI != nil && !a.NoUI {
		UI.Stop(a.Project)
	}
	return map[string]any{"ok": true}, 0, nil
}

func cmdAnswers(a *App, args []string) (any, int, error) {
	fs := newFlags("answers")
	round := fs.Int("round", 0, "round number (default: the latest answered one)")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	var lines []string
	var n int
	_, err := questions.Mutate(a.Project, func(st *questions.Store, s *state.State) error {
		r := st.Round(*round)
		if *round == 0 {
			r = st.Current()
		}
		if r == nil {
			return refuse("unknown-round", "There is no such round.").fix("Run `questions list` to see the rounds.")
		}
		if r.Status == questions.Published {
			return refuse("round-not-answered", "Round %d has not been sent by the user yet.", r.N).
				fix("Do nothing and end your turn: you will be told when the user sends it.")
		}
		if r.Status != questions.Answered && r.Status != questions.Read {
			return refuse("round-not-answered", "Round %d was never shown.", r.N).fix("Publish it with `questions publish`.")
		}
		n, lines = r.N, questions.Lines(r, s)
		if r.Status == questions.Answered {
			r.Status, r.ReadAt = questions.Read, nowSeconds()
		}
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	s, _ := state.Load(a.Project)
	ph := s.Phase
	return map[string]any{"round": n, "answers": strings.Join(lines, "\n"), "remainingBudget": s.Remaining(ph),
		"next": "These are saved already; do not record them again and do not repeat them to the user. Publish the next round with `questions add --publish`, or run `questions done` when there are no more questions."}, 0, nil
}
