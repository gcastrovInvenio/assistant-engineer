package state

import (
	"encoding/json"
	"errors"
	"fmt"
)

// ErrAnswerTooLong is returned for a short answer of more than 200 characters.
var ErrAnswerTooLong = errors.New("answer-too-long: keep it short (200 characters at most)")

// ParseValue validates an answer against its question type (StR-04).
func ParseValue(q *Question, raw json.RawMessage) (any, error) {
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
		if len([]rune(v)) > MaxShortAnswer {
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
		if len([]rune(v.Correction)) > MaxShortAnswer {
			return nil, ErrAnswerTooLong
		}
		return v, nil
	}
	return nil, errors.New("unknown question type")
}
