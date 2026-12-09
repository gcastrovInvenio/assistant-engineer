package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"time"

	"assistantengineer/internal/state"
	"assistantengineer/internal/ui"
)

type questionFile struct {
	Title     string            `json:"title"`
	Phase     string            `json:"phase"`
	Labels    map[string]string `json:"labels"`
	Questions []state.Question  `json:"questions"`
}

func interviewPhase(p string) bool { return p == "brs" || p == "strs" }

// limitInfo describes the questions that did not fit in the budget.
type limitInfo struct {
	Queued, Assumed []string
}

// requireLanguage is exit 4 while the user has not chosen a language (SwR-006).
func requireLanguage(s *state.State) error {
	if s.Language == "" {
		return needLanguage()
	}
	return nil
}

// asValidation turns a state.ValidationError into a refusal with its reason.
func asValidation(err error) error {
	var ve *state.ValidationError
	if errors.As(err, &ve) {
		return refuse(ve.Reason, "%s", ve.Msg)
	}
	return err
}

// assumptionFor keeps a proposal that is not crucial as a visible assumption
// instead of a question (SwR-020).
func assumptionFor(q state.Question, phase string) state.Answer {
	v := q.Proposal
	if v == nil {
		v = q.Text
	}
	return state.Answer{ID: q.ID, Phase: phase, Question: q.Text, Type: q.Type, Value: v, Source: state.SourceAssumption, Via: state.ModeChat}
}

// prepare validates a batch, applies the question limit and stores the queue.
// Proposals without `crucial` and the questions over the limit become
// assumptions; the second case is reported as limit-reached (SwR-016, SwR-017, SwR-020).
func prepare(a *App, qf *questionFile) (*state.State, *limitInfo, error) {
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, nil, err
	}
	if qf.Phase == "" {
		qf.Phase = s.Phase
	}
	if qf.Phase != "brs" && qf.Phase != "strs" && qf.Phase != "syrs" && qf.Phase != "srs" {
		return nil, nil, usage("phase must be brs, strs, syrs or srs")
	}
	if len(qf.Questions) == 0 {
		return nil, nil, usage("the file has no questions")
	}
	if qf.Phase == "strs" && !s.SizeConfirmed {
		return nil, nil, refuse("size-not-confirmed", "The project size is not confirmed yet. Run `classify`, explain the result to the user and run `confirm size`.")
	}
	seen := map[string]bool{}
	var queue []state.Question
	var assumed []state.Answer
	for i := range qf.Questions {
		q := qf.Questions[i]
		q.Phase = qf.Phase
		if err := q.Validate(); err != nil {
			return nil, nil, asValidation(err)
		}
		if seen[q.ID] {
			return nil, nil, usage("question id %s appears twice", q.ID)
		}
		seen[q.ID] = true
		if _, ans := s.FindAnswer(q.ID); ans != nil {
			if ans.Phase != qf.Phase {
				return nil, nil, usage("question id %s was already used in phase %s; ids must be unique", q.ID, ans.Phase)
			}
			queue = append(queue, q)
			continue
		}
		if q.Type != "assumption" && q.Crucial == "" && interviewPhase(qf.Phase) {
			assumed = append(assumed, assumptionFor(q, qf.Phase))
			continue
		}
		queue = append(queue, q)
	}
	info := &limitInfo{}
	if interviewPhase(qf.Phase) {
		room := s.Remaining(qf.Phase)
		var fit []state.Question
		for _, q := range queue {
			if _, ans := s.FindAnswer(q.ID); ans != nil || q.Type == "assumption" {
				fit = append(fit, q)
				continue
			}
			if room > 0 {
				room--
				fit = append(fit, q)
				continue
			}
			assumed = append(assumed, assumptionFor(q, qf.Phase))
			info.Assumed = append(info.Assumed, q.ID)
		}
		queue = fit
	}
	s, err = state.Update(a.Project, func(st *state.State) error {
		for _, x := range assumed {
			st.SetAnswer(x)
		}
		st.Queue = queue
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	info.Queued = idsOf(queue)
	if len(info.Assumed) > 0 {
		return s, info, refuse("limit-reached", "The question limit of %s (%d) is reached. The extra questions were saved as assumptions the user can correct; ask only the ones that were queued.", qf.Phase, state.Budget(s.Size)).
			with("queued", info.Queued).with("savedAsAssumptions", info.Assumed)
	}
	return s, info, nil
}

func cmdQueue(a *App, args []string) (any, int, error) {
	fs := newFlags("queue")
	file := fs.String("file", "-", "questions JSON file, or - for standard input")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	var qf questionFile
	b, err := a.readFileOrStdin(*file)
	if err != nil {
		return nil, 0, err
	}
	if err := json.Unmarshal(b, &qf); err != nil {
		return nil, 0, usage("questions file is not valid JSON: %v", err)
	}
	s, _, err := prepare(a, &qf)
	if err != nil {
		return nil, 0, err
	}
	return map[string]any{"queued": len(s.Queue), "remainingBudget": s.Remaining(qf.Phase)}, 0, nil
}

func cmdNext(a *App, args []string) (any, int, error) {
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil {
		return nil, 0, err
	}
	q := s.NextQuestion()
	total := len(s.Queue)
	if q == nil {
		return map[string]any{"done": true, "answered": total, "total": total}, 0, nil
	}
	return map[string]any{"done": false, "question": q, "number": total - len(s.Unanswered()) + 1, "total": total,
		"how": "Ask it in the chat exactly once, offering the options. Then record the reply with `answer set --id " + q.ID + " --value <json>`."}, 0, nil
}

func cmdAsk(a *App, args []string) (any, int, error) {
	fs := newFlags("ask")
	file := fs.String("file", "", "questions JSON file")
	resume := fs.Bool("resume", false, "ask the queued questions that are still unanswered")
	noOpen := fs.Bool("no-open", false, "do not try to open the browser; print the link")
	timeout := fs.Duration("timeout", 2*time.Hour, "overall limit")
	loadTimeout := fs.Duration("load-timeout", 10*time.Second, "how long to wait for the page to open")
	if _, err := parseFlags(fs, args); err != nil {
		return nil, 0, err
	}
	s, err := state.Load(a.Project)
	if err != nil {
		return nil, 0, err
	}
	if err := requireLanguage(s); err != nil { // SwR-006
		return nil, 0, err
	}
	var qf questionFile
	if *resume {
		qf = questionFile{Phase: s.Phase, Questions: s.Queue}
		if len(s.Queue) > 0 {
			qf.Phase = s.Queue[0].Phase
		}
	} else {
		if *file == "" {
			return nil, 0, usage("--file or --resume is required")
		}
		b, err := a.readFileOrStdin(*file)
		if err != nil {
			return nil, 0, err
		}
		if err := json.Unmarshal(b, &qf); err != nil {
			return nil, 0, usage("questions file is not valid JSON: %v", err)
		}
	}
	if s, _, err = prepare(a, &qf); err != nil {
		return nil, 0, err
	}
	pending := s.Unanswered()
	if len(pending) == 0 {
		return map[string]any{"status": ui.Complete, "answered": idsOf(s.Queue), "remaining": []string{}, "answers": savedAnswers(s), "message": "Every queued question already has an answer."}, 0, nil
	}
	if s.Mode == state.ModeChat { // SwR-071: no port is opened, the questions go to the chat as text
		return map[string]any{"status": "chat", "channel": "chat", "questions": pending, "text": chatText(pending),
			"message": "The user answers in the chat. Ask these one at a time with `next` and record each reply with `answer set`. Run `set mode ui` only if the user asks to go back."}, 0, nil
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt) // answers are saved as they arrive, so a hard stop loses nothing
	defer stop()
	out, err := ui.Run(ctx, ui.Options{Project: a.Project, Mode: "ask", Phase: qf.Phase, Title: qf.Title, Labels: qf.Labels,
		Questions: pending, Total: len(qf.Questions), NoOpen: *noOpen, Timeout: *timeout, LoadTimeout: *loadTimeout, Notice: a.Err})
	if err != nil {
		return nil, 0, err
	}
	after, _ := state.Load(a.Project)
	res := map[string]any{"status": out.Status, "answered": out.Answered, "remaining": out.Remaining, "browserOpened": out.Opened}
	if after != nil {
		res["answers"] = savedAnswers(after)
	}
	if out.Message != "" {
		res["message"] = out.Message
	}
	if out.Status == ui.Closed || out.Status == ui.NotLoaded {
		res["options"] = []string{"ui", "chat"} // SwR-070: the user may retry the interface or answer in the chat
	}
	if after != nil {
		if d := after.UnresolvedDelegations(); len(d) > 0 {
			res["delegated"] = d
			res["delegatedNext"] = "The user asked you to decide these. Pick a sensible value for each and record it with `answer set --delegated`; it stays visible as a delegated answer the user can correct."
		}
	}
	if out.Status == ui.SwitchToChat {
		res["message"] = "The user continues in the chat. Answers so far are saved. Ask the rest with `next`."
	}
	return res, ExitOK, nil
}

// savedAnswers lists what the queue already has, without internals.
func savedAnswers(s *state.State) []map[string]any {
	out := []map[string]any{}
	for _, q := range s.Queue {
		if _, x := s.FindAnswer(q.ID); x != nil {
			out = append(out, map[string]any{"id": x.ID, "value": x.Value, "source": x.Source})
		}
	}
	return out
}

func chatText(qs []state.Question) string {
	var b strings.Builder
	for i, q := range qs {
		fmt.Fprintf(&b, "%d. %s\n", i+1, q.Text)
		for _, o := range q.Options {
			fmt.Fprintf(&b, "   - %s\n", o.Label)
		}
	}
	return b.String()
}

func idsOf(qs []state.Question) []string {
	var out []string
	for _, q := range qs {
		out = append(out, q.ID)
	}
	return out
}

func cmdAnswer(a *App, args []string) (any, int, error) {
	if len(args) == 0 {
		return nil, 0, usage("usage: answer set|list|delegate")
	}
	switch args[0] {
	case "list":
		fs := newFlags("answer list")
		phase := fs.String("phase", "", "only this phase")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		s, err := state.Load(a.Project)
		if err != nil {
			return nil, 0, err
		}
		var out []state.Answer
		for _, x := range s.Answers {
			if *phase == "" || x.Phase == *phase {
				out = append(out, x)
			}
		}
		return map[string]any{"answers": out}, 0, nil
	case "set", "delegate":
		fs := newFlags("answer set")
		id := fs.String("id", "", "question id")
		phase := fs.String("phase", "", "phase (default: the current one)")
		text := fs.String("question", "", "question text, when it is not in the queue")
		typ := fs.String("type", "", "question type, when it is not in the queue")
		val := fs.String("value", "", "the answer as JSON (for example \"yes\", 3, [\"a\",\"b\"])")
		assumption := fs.Bool("assumption", false, "the agent proposes this value (visible, correctable)")
		delegated := fs.Bool("delegated", false, "the user said \"you decide\" and the agent chose this value")
		if _, err := parseFlags(fs, args[1:]); err != nil {
			return nil, 0, err
		}
		if *id == "" {
			return nil, 0, usage("--id is required")
		}
		s, err := state.Update(a.Project, func(s *state.State) error {
			ph := *phase
			if ph == "" {
				ph = s.Phase
			}
			ans := state.Answer{ID: *id, Phase: ph, Question: *text, Type: *typ, Via: state.ModeChat, Source: state.SourceUser}
			var q *state.Question
			for i := range s.Queue {
				if s.Queue[i].ID == *id {
					q = &s.Queue[i]
				}
			}
			if q != nil {
				ans.Phase, ans.Question, ans.Type = q.Phase, q.Text, q.Type
			}
			if ans.Type == "" {
				ans.Type = "short"
			}
			_, prev := s.FindAnswer(*id)
			if args[0] == "delegate" {
				ans.Source, ans.Value = state.SourceDelegated, nil
			} else {
				if *val == "" {
					return errors.New("--value is required (JSON)")
				}
				raw := json.RawMessage(*val)
				if !json.Valid(raw) {
					raw, _ = json.Marshal(*val) // a bare word is taken as a string
				}
				if q != nil {
					v, err := ui.ParseValue(q, raw)
					if errors.Is(err, ui.ErrAnswerTooLong) {
						return refuse("answer-too-long", "A short answer can have at most %d characters.", state.MaxShortAnswer)
					}
					if err != nil {
						return err
					}
					ans.Value = v
				} else if err := json.Unmarshal(raw, &ans.Value); err != nil {
					return err
				}
				switch {
				case *delegated:
					ans.Source = state.SourceDelegated
				case *assumption:
					ans.Source = state.SourceAssumption
				}
				if (ans.Type == "short" || ans.Type == "") && q == nil {
					if sv, ok := ans.Value.(string); ok && len([]rune(sv)) > state.MaxShortAnswer {
						return refuse("answer-too-long", "A short answer can have at most %d characters.", state.MaxShortAnswer)
					}
				}
			}
			if ans.Type == "assumption" && ans.Source == state.SourceUser {
				ans.Source = state.SourceAssumption
			}
			// the budget only counts questions that are new and not assumptions
			if prev == nil && ans.Source == state.SourceUser && ans.Type != "assumption" && interviewPhase(ans.Phase) && s.Remaining(ans.Phase) == 0 {
				return refuse("limit-reached", "The question limit of %s (%d) is reached. Record this as an assumption with --assumption instead of asking", ans.Phase, state.Budget(s.Size))
			}
			s.SetAnswer(ans)
			return nil
		})
		if err != nil {
			return nil, 0, err
		}
		ph := s.Phase
		if _, x := s.FindAnswer(*id); x != nil {
			ph = x.Phase
		}
		return map[string]any{"saved": *id, "asked": s.Asked(ph), "remaining": s.Remaining(ph)}, 0, nil
	}
	return nil, 0, usage("usage: answer set|list|delegate")
}

var _ = strings.TrimSpace
