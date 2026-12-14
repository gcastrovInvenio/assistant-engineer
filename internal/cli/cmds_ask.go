package cli

import (
	"encoding/json"
	"errors"
	"strings"

	"assistantengineer/internal/questions"
	"assistantengineer/internal/state"
)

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

// planRound validates a batch against the project state and applies the
// question limit. Questions that are not crucial and the ones over the limit
// become assumptions; the second case is reported as limit-reached (SwR-016,
// SwR-017, SwR-020). Questions of a follow-up round are free. It changes nothing.
func planRound(s *state.State, phase string, qs []state.Question, followup bool) (queue []state.Question, assumed []state.Answer, info *limitInfo, err error) {
	if phase == "" {
		phase = s.Phase
	}
	if phase != "brs" && phase != "strs" && phase != "syrs" && phase != "srs" {
		return nil, nil, nil, usage("phase must be brs, strs, syrs or srs")
	}
	if len(qs) == 0 {
		return nil, nil, nil, usage("the round has no questions")
	}
	seen := map[string]bool{}
	for i := range qs {
		q := qs[i]
		q.Phase = phase
		q.Followup = followup
		if err := q.Validate(); err != nil {
			return nil, nil, nil, asValidation(err)
		}
		if seen[q.ID] {
			return nil, nil, nil, usage("question id %s appears twice", q.ID)
		}
		seen[q.ID] = true
		if interviewPhase(phase) && !state.IsSizeQuestion(q.ID) && !s.SizeConfirmed {
			return nil, nil, nil, refuse("size-not-confirmed", "The project size is not confirmed yet, so only the sizing questions (ids starting with size-) can be asked.").
				fix("Ask the sizing questions first, run `classify`, explain the result to the user in two sentences, confirm it with one form question and run `confirm size`. Then add the interview questions.")
		}
		if _, ans := s.FindAnswer(q.ID); ans != nil {
			if ans.Phase != phase {
				return nil, nil, nil, usage("question id %s was already used in phase %s; ids must be unique", q.ID, ans.Phase)
			}
			queue = append(queue, q)
			continue
		}
		if q.Type != "assumption" && q.Crucial == "" && !followup && interviewPhase(phase) && !state.IsSizeQuestion(q.ID) {
			assumed = append(assumed, assumptionFor(q, phase))
			continue
		}
		queue = append(queue, q)
	}
	info = &limitInfo{}
	if interviewPhase(phase) && !followup {
		room := s.Remaining(phase)
		var fit []state.Question
		for _, q := range queue {
			if _, ans := s.FindAnswer(q.ID); ans != nil || q.Type == "assumption" || state.IsSizeQuestion(q.ID) {
				fit = append(fit, q)
				continue
			}
			if room > 0 {
				room--
				fit = append(fit, q)
				continue
			}
			assumed = append(assumed, assumptionFor(q, phase))
			info.Assumed = append(info.Assumed, q.ID)
		}
		queue = fit
	}
	info.Queued = idsOf(queue)
	return queue, assumed, info, nil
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
			q := lookupQuestion(a, s, *id)
			if q != nil {
				ans.Phase, ans.Question, ans.Type, ans.Followup = q.Phase, q.Text, q.Type, q.Followup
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
					v, err := state.ParseValue(q, raw)
					if errors.Is(err, state.ErrAnswerTooLong) {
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
			// interview questions can only be answered once the size is confirmed
			if prev == nil && ans.Source == state.SourceUser && ans.Type != "assumption" && interviewPhase(ans.Phase) && !state.IsSizeQuestion(*id) && !s.SizeConfirmed {
				return refuse("size-not-confirmed", "The project size is not confirmed yet, so only the sizing questions (%s) can be answered.", strings.Join(state.SizeQuestionIDs, ", ")).
					fix("Ask the sizing questions first, run `classify`, explain the result to the user in two sentences, confirm it with one form question and run `confirm size`. Then ask the interview questions.")
			}
			// the budget only counts questions that are new and not assumptions
			if prev == nil && ans.Source == state.SourceUser && ans.Type != "assumption" && !ans.Followup && interviewPhase(ans.Phase) && !state.IsSizeQuestion(*id) && s.Remaining(ans.Phase) == 0 {
				return refuse("limit-reached", "The question limit of %s (%d) is reached. Record this as an assumption with --assumption instead of asking", ans.Phase, state.Budget(s.Size)).
					fix("Do not ask this question. Record it as an assumption with `answer set --assumption`, and confirm that assumption with the user in the chat, one form question per assumption.")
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

// lookupQuestion finds a question by id in the queue the chat form uses and,
// failing that, in the stored rounds, so `answer set` validates against what
// was actually asked.
func lookupQuestion(a *App, s *state.State, id string) *state.Question {
	for i := range s.Queue {
		if s.Queue[i].ID == id {
			return &s.Queue[i]
		}
	}
	st, _ := questions.Open(a.Project, s.QuestionsSum)
	if q, _ := st.Find(id); q != nil {
		c := *q
		return &c
	}
	return nil
}
