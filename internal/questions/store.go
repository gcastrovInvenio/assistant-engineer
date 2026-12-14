package questions

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"time"

	"assistantengineer/internal/state"
)

// File names inside .assistantengineer/.
const (
	FileName     = "questions.json"
	RejectedName = "questions.rejected.json"
	SchemaVer    = 1
)

// Round statuses.
const (
	Draft     = "draft"     // written, not shown yet
	Published = "published" // shown to the user
	Answered  = "answered"  // the user sent it, the agent has not read it
	Read      = "read"      // the agent read the answers
	Archived  = "archived"
)

// Round is one set of questions the user answers together.
type Round struct {
	N           int              `json:"n"`
	Phase       string           `json:"phase"`
	Title       string           `json:"title,omitempty"`
	Followup    bool             `json:"followup,omitempty"` // never counts against the limit
	Status      string           `json:"status"`
	Questions   []state.Question `json:"questions"`
	Archived    []string         `json:"archivedIds,omitempty"`
	CreatedAt   string           `json:"createdAt"`
	StartedAt   string           `json:"startedAt,omitempty"` // when the user could first see it (seconds)
	EndedAt     string           `json:"endedAt,omitempty"`   // when the user sent it (seconds)
	ReadAt      string           `json:"readAt,omitempty"`
	NotifiedAt  string           `json:"notifiedAt,omitempty"` // the channel told the agent
	OverTimeout bool             `json:"overTimeout,omitempty"`
	Shown       bool             `json:"shown,omitempty"` // the local page is showing it
}

// Store is the content of questions.json.
type Store struct {
	SchemaVersion int     `json:"schemaVersion"`
	Rounds        []Round `json:"rounds"`
	Done          bool    `json:"done,omitempty"`     // no more questions
	UseChat       bool    `json:"useChat,omitempty"`  // the rest of the questions go in the chat
	Failures      int     `json:"failures,omitempty"` // failed attempts to add a round, in a row
}

// Repair says what the tolerant reader had to do. It is for the agent only.
type Repair struct {
	From     string   `json:"from"` // backup | salvage | empty
	Rejected []string `json:"rejected,omitempty"`
}

func Path(project string) string {
	return filepath.Join(project, state.Dir, FileName)
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func sum(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Current is the round the user is looking at or has just answered: the last
// one that is not a draft or archived.
func (s *Store) Current() *Round {
	for i := len(s.Rounds) - 1; i >= 0; i-- {
		switch s.Rounds[i].Status {
		case Published, Answered, Read:
			return &s.Rounds[i]
		}
	}
	return nil
}

// Draft returns the round being prepared, if any.
func (s *Store) Draft() *Round {
	for i := len(s.Rounds) - 1; i >= 0; i-- {
		if s.Rounds[i].Status == Draft {
			return &s.Rounds[i]
		}
	}
	return nil
}

// Round finds a round by number.
func (s *Store) Round(n int) *Round {
	for i := range s.Rounds {
		if s.Rounds[i].N == n {
			return &s.Rounds[i]
		}
	}
	return nil
}

// Live lists the questions of a round that are not archived.
func (r *Round) Live() []state.Question {
	gone := map[string]bool{}
	for _, id := range r.Archived {
		gone[id] = true
	}
	var out []state.Question
	for _, q := range r.Questions {
		if !gone[q.ID] {
			out = append(out, q)
		}
	}
	return out
}

// Find looks a question up in every round.
func (s *Store) Find(id string) (*state.Question, *Round) {
	for i := range s.Rounds {
		for j := range s.Rounds[i].Questions {
			if s.Rounds[i].Questions[j].ID == id {
				return &s.Rounds[i].Questions[j], &s.Rounds[i]
			}
		}
	}
	return nil, nil
}

// ---- reading, tolerant to damage (P5, P6, P9) ----

// Open loads the store without writing anything. It never fails because of a
// damaged file: it uses the backup, keeps the valid questions and says what it
// did. `wantSum` is the fingerprint kept in state.json ("" when unknown).
func Open(project, wantSum string) (*Store, *Repair) {
	p := Path(project)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) && wantSum == "" {
		return &Store{SchemaVersion: SchemaVer}, nil
	}
	if err == nil {
		if st, rep := parse(b); st != nil {
			return st, rep
		}
	}
	if bb, berr := os.ReadFile(p + ".bak"); berr == nil {
		if st, rep := parse(bb); st != nil {
			if rep == nil {
				rep = &Repair{}
			}
			rep.From = "backup"
			return st, rep
		}
	}
	return &Store{SchemaVersion: SchemaVer}, &Repair{From: "empty"}
}

// parse reads one copy of the file: valid questions stay, the others are
// reported as rejected (the caller saves them aside).
func parse(b []byte) (*Store, *Repair) {
	var st Store
	if json.Unmarshal(b, &st) != nil {
		return nil, nil
	}
	if st.SchemaVersion == 0 {
		st.SchemaVersion = SchemaVer
	}
	var rep *Repair
	for i := range st.Rounds {
		r := &st.Rounds[i]
		var keep []state.Question
		for _, q := range r.Questions {
			if err := q.Validate(); err != nil {
				if rep == nil {
					rep = &Repair{From: "salvage"}
				}
				rep.Rejected = append(rep.Rejected, q.ID)
				continue
			}
			keep = append(keep, q)
		}
		r.Questions = keep
	}
	return &st, rep
}

// ---- writing (P2, P3, P4) ----

// Mutate changes the store under the state lock. The file is written
// atomically, the previous good copy is kept as .bak, and the fingerprint goes
// into state.json. A repair done while reading is returned.
func Mutate(project string, fn func(st *Store, s *state.State) error) (*Repair, error) {
	var rep *Repair
	_, err := state.Update(project, func(s *state.State) error {
		var st *Store
		st, rep = Open(project, s.QuestionsSum)
		if err := fn(st, s); err != nil {
			return err
		}
		return write(project, st, s, rep)
	})
	return rep, err
}

func write(project string, st *Store, s *state.State, rep *Repair) error {
	st.SchemaVersion = SchemaVer
	b, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	dir := filepath.Join(project, state.Dir)
	p := Path(project)
	if old, err := os.ReadFile(p); err == nil {
		if _, r := parse(old); r == nil || len(r.Rejected) == 0 { // only a good copy becomes the backup
			if json.Valid(old) {
				_ = os.WriteFile(p+".bak", old, 0o644)
			}
		}
	}
	if rep != nil && len(rep.Rejected) > 0 {
		saveRejected(project, rep.Rejected)
	}
	tmp, err := os.CreateTemp(dir, "questions-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, p); err != nil {
		os.Remove(name)
		return err
	}
	s.QuestionsSum = sum(b)
	return nil
}

// saveRejected keeps the ids of the questions set aside, so nothing is lost silently.
func saveRejected(project string, ids []string) {
	p := filepath.Join(project, state.Dir, RejectedName)
	var all []string
	if b, err := os.ReadFile(p); err == nil {
		_ = json.Unmarshal(b, &all)
	}
	b, _ := json.MarshalIndent(append(all, ids...), "", "  ")
	_ = os.WriteFile(p, b, 0o644)
}

// Repair forces a read-and-rewrite (the `questions repair` command).
func RepairNow(project string) (*Repair, error) {
	return Mutate(project, func(*Store, *state.State) error { return nil })
}

// Load is the read-only view for commands that change nothing and for the
// local server: the store as it is, plus what was wrong with it.
func Load(project string) (*Store, *Repair) {
	s, err := state.Load(project)
	if err != nil {
		return &Store{SchemaVersion: SchemaVer}, nil
	}
	return Open(project, s.QuestionsSum)
}
