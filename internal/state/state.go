// Package state stores the progress of an interview inside the user's project.
//
// The state lives in <project>/.assistantengineer/state.json. Writes are atomic
// and keep a backup so a crash never loses answers (StR-07, StR-19).
package state

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const (
	SchemaVersion = 2
	Dir           = ".assistantengineer"
	FileName      = "state.json"
)

// Document phases in the only order they can be opened.
var DocPhases = []string{"brs", "strs", "syrs", "srs"}

// MaxShortAnswer is the longest short-text answer in characters (SwR-018).
const MaxShortAnswer = 200

// Phase statuses.
const (
	StatusLocked           = "locked"
	StatusOpen             = "open"
	StatusAwaitingApproval = "awaiting_approval"
	StatusApproved         = "approved"
)

// The mode field stays in the file so that old projects still load; it always
// reads "chat". Where an answer came from is recorded per answer in Via.
const ModeChat = "chat"

// Answer channels (Answer.Via).
const ViaUI = "ui"

// Answer sources.
const (
	SourceUser       = "user"
	SourceDelegated  = "delegated"  // the user asked the agent to decide
	SourceAssumption = "assumption" // proposed by the agent, visible and correctable
)

type Attestation struct {
	Result string `json:"result"` // pass | fail
	Note   string `json:"note,omitempty"`
	At     string `json:"at"`
}

type PhaseState struct {
	Status        string                 `json:"status"`
	Attestations  map[string]Attestation `json:"attestations,omitempty"`
	GatePassed    bool                   `json:"gatePassed"`
	GateCheckedAt string                 `json:"gateCheckedAt,omitempty"`
	ApprovalAsked string                 `json:"approvalAskedAt,omitempty"`
	ApprovedAt    string                 `json:"approvedAt,omitempty"`
	ApprovalQuote string                 `json:"approvalQuote,omitempty"`
}

type Signals struct {
	UsersOver1000       bool     `json:"usersOver1000"`
	ComplexArchitecture bool     `json:"complexArchitecture"`
	ArchitectureReasons []string `json:"architectureReasons,omitempty"`
	SensitiveData       bool     `json:"sensitiveData"`
	LegalProcesses      bool     `json:"legalProcesses"`
	ManualLabor         bool     `json:"manualLabor"`
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
	Hint  string `json:"hint,omitempty"`
}

// Question is one item shown to the user, in the interface or in the chat.
type Question struct {
	ID           string   `json:"id"`
	Phase        string   `json:"phase,omitempty"`
	Text         string   `json:"text"`
	Why          string   `json:"why,omitempty"`
	Analogy      string   `json:"analogy,omitempty"`
	Technical    bool     `json:"technical,omitempty"` // contains a technical term: needs Why and Analogy (StR-05)
	Type         string   `json:"type"`                // single | multi | scale | points | short | assumption
	Options      []Option `json:"options,omitempty"`
	Min          int      `json:"min,omitempty"`
	Max          int      `json:"max,omitempty"`
	LowLabel     string   `json:"lowLabel,omitempty"`
	HighLabel    string   `json:"highLabel,omitempty"`
	Points       int      `json:"points,omitempty"` // total to distribute for type "points"
	Required     bool     `json:"required,omitempty"`
	Crucial      string   `json:"crucial,omitempty"`      // why only the user can decide this, in terms of the architecture (SwR-020)
	Detail       string   `json:"detail,omitempty"`       // shown only when the user asks for more (SwR-023)
	Proposal     any      `json:"proposal,omitempty"`     // the value kept when the question is not crucial and becomes an assumption
	PersonalData bool     `json:"personalData,omitempty"` // an affirmative answer means the product handles personal data (SwR-036)
	Diagram      string   `json:"diagram,omitempty"`      // diagram DSL, rendered by the helper
	Followup     bool     `json:"followup,omitempty"`     // belongs to a follow-up round: it never counts against the question limit
}

type Answer struct {
	ID       string `json:"id"`
	Phase    string `json:"phase"`
	Question string `json:"question"`
	Type     string `json:"type"`
	Value    any    `json:"value"`
	Source   string `json:"source"`
	Via      string `json:"via"` // ui | chat
	At       string `json:"answeredAt"`
	Followup bool   `json:"followup,omitempty"` // answered in a follow-up round: not counted against the limit
}

// Decision is a choice the agent made for the user and explained (SwR-030).
type Decision struct {
	ID          string           `json:"id"`
	Phase       string           `json:"phase,omitempty"`
	Topic       string           `json:"topic,omitempty"` // for example "lint"
	Description string           `json:"description"`
	Options     []DecisionOption `json:"options"`
	Chosen      string           `json:"chosen"`
	Reason      string           `json:"reason"`
	At          string           `json:"at"`
}

type DecisionOption struct {
	Name    string `json:"name"`
	Outcome string `json:"outcome"` // what this option means for the user, in plain words
}

// Reference is a product the user wants to resemble (StR-26, SwR-034).
type Reference struct {
	Name   string   `json:"name"`
	Status string   `json:"status"` // permission-pending | granted | denied
	Notes  []string `json:"notes,omitempty"`
	At     string   `json:"at"`
}

const (
	RefPending = "permission-pending"
	RefGranted = "granted"
	RefDenied  = "denied"
)

type State struct {
	SchemaVersion   int                    `json:"schemaVersion"`
	Project         string                 `json:"project,omitempty"`
	Language        string                 `json:"language,omitempty"`
	Mode            string                 `json:"mode"`
	Idea            string                 `json:"idea,omitempty"`
	Size            string                 `json:"size,omitempty"` // only set once the user confirms it (SwR-015)
	SizeProposed    string                 `json:"sizeProposed,omitempty"`
	SizeReasons     []string               `json:"sizeReasons,omitempty"`
	SizeConfirmed   bool                   `json:"sizeConfirmed"`
	SizeConfirmedAt string                 `json:"sizeConfirmedAt,omitempty"`
	LegacyAsked     map[string]int         `json:"legacyAsked,omitempty"` // per phase: questions already asked when an older project was migrated; the budget check never allows fewer than this
	DurationMonths  float64                `json:"durationMonths,omitempty"`
	Signals         Signals                `json:"signals"`
	Phase           string                 `json:"phase"` // current document phase, "build" or "done"
	Phases          map[string]*PhaseState `json:"phases"`
	Answers         []Answer               `json:"answers"`
	Decisions       []Decision             `json:"decisions"`
	References      []Reference            `json:"references"`
	PersonalData    bool                   `json:"personalData"`
	ResultsAccepted string                 `json:"resultsAcceptedAt,omitempty"` // the user said they want to see the results (SwR-044)
	Finished        bool                   `json:"finished,omitempty"`
	Queue           []Question             `json:"queue,omitempty"`
	QuestionsSum    string                 `json:"questionsSha256,omitempty"` // fingerprint of the last questions.json the helper wrote
	ExtraPending    []string               `json:"extraPendingMarkers,omitempty"`
	Restored        bool                   `json:"-"` // set when Load had to use the backup
	CreatedAt       string                 `json:"createdAt"`
	UpdatedAt       string                 `json:"updatedAt"`
}

var ErrNotInitialised = errors.New("no assistantengineer state in this folder; run `init` first")

func Now() string { return time.Now().UTC().Format(time.RFC3339) }

func Path(project string) string { return filepath.Join(project, Dir, FileName) }

// New returns a fresh state with only the first phase open.
func New() *State {
	s := &State{Decisions: []Decision{}, References: []Reference{}, SchemaVersion: SchemaVersion, Mode: ModeChat, Phase: "brs", Phases: map[string]*PhaseState{}, CreatedAt: Now()}
	for i, p := range DocPhases {
		st := StatusLocked
		if i == 0 {
			st = StatusOpen
		}
		s.Phases[p] = &PhaseState{Status: st}
	}
	return s
}

// Load reads the state. If the main file is damaged it falls back to the backup.
func Load(project string) (*State, error) {
	p := Path(project)
	b, err := os.ReadFile(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNotInitialised
	}
	if err != nil {
		return nil, err
	}
	var s State
	if jerr := json.Unmarshal(b, &s); jerr != nil {
		bb, berr := os.ReadFile(p + ".bak")
		s = State{}
		if berr != nil || json.Unmarshal(bb, &s) != nil {
			return nil, fmt.Errorf("state file is damaged and no usable backup exists: %w", jerr)
		}
		// put the good copy back so the next read is clean (SwR-028)
		if tmp := p + ".restore"; os.WriteFile(tmp, bb, 0o644) == nil {
			_ = os.Rename(tmp, p)
		}
		s.Restored = true
	}
	s.normalise()
	return &s, nil
}

func (s *State) normalise() {
	if s.Phases == nil {
		s.Phases = map[string]*PhaseState{}
	}
	for _, p := range DocPhases {
		if s.Phases[p] == nil {
			s.Phases[p] = &PhaseState{Status: StatusLocked}
		}
	}
	s.Mode = ModeChat
	if s.SchemaVersion < SchemaVersion {
		// Older projects may have been blocked by the old counting rule (sizing questions
		// counted against the budget). The answers are never changed: the questions already
		// asked are tolerated, but nothing beyond them.
		for _, ph := range []string{"brs", "strs"} {
			if n := s.Asked(ph); n > 0 {
				if s.LegacyAsked == nil {
					s.LegacyAsked = map[string]int{}
				}
				s.LegacyAsked[ph] = n
			}
		}
		s.SchemaVersion = SchemaVersion
	}
	if s.Decisions == nil {
		s.Decisions = []Decision{}
	}
	if s.References == nil {
		s.References = []Reference{}
	}
}

// Save writes atomically and keeps the previous version as a backup.
func Save(project string, s *State) error {
	s.UpdatedAt = Now()
	dir := filepath.Join(project, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	p := Path(project)
	if old, err := os.ReadFile(p); err == nil {
		_ = os.WriteFile(p+".bak", old, 0o644)
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "state-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		_ = tmp.Close()
		_ = os.Remove(name)
		return err
	}
	if err := tmp.Sync(); err != nil { // to disk before the rename (SwR-025)
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	return os.Rename(name, p)
}

// Update loads, mutates and saves the state under a lock.
func Update(project string, fn func(*State) error) (*State, error) {
	unlock, err := lock(project)
	if err != nil {
		return nil, err
	}
	defer unlock()
	s, err := Load(project)
	if err != nil {
		return nil, err
	}
	if err := fn(s); err != nil {
		return nil, err
	}
	return s, Save(project, s)
}

// Init creates the state file. It refuses to overwrite an existing one.
func Init(project string) (*State, error) {
	if _, err := os.Stat(Path(project)); err == nil {
		return nil, errors.New("state already exists; use `status` to see it")
	}
	s := New()
	return s, Save(project, s)
}

func lock(project string) (func(), error) {
	dir := filepath.Join(project, Dir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	lp := filepath.Join(dir, "state.lock")
	deadline := time.Now().Add(3 * time.Second)
	for {
		f, err := os.OpenFile(lp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			f.Close()
			return func() { os.Remove(lp) }, nil
		}
		if fi, serr := os.Stat(lp); serr == nil && time.Since(fi.ModTime()) > 30*time.Second {
			os.Remove(lp) // stale lock from a crashed run
			continue
		}
		if time.Now().After(deadline) {
			return nil, errors.New("state is locked by another run; try again in a moment")
		}
		time.Sleep(25 * time.Millisecond)
	}
}

// ---- queries ----

// Budget is the maximum number of questions per interview phase (StR-03).
func Budget(size string) int {
	switch size {
	case "small":
		return 7
	case "medium":
		return 10
	case "large":
		return 20
	}
	return 0 // size unknown: only the sizing questions (size-*) may be asked, and they are free
}

// SizeQuestionIDs are the only sizing questions. They are setup, not interview
// questions: they never count against the budget.
var SizeQuestionIDs = []string{"size-months", "size-users", "size-architecture", "size-sensitive-data", "size-legal", "size-manual-labor"}

// IsSizeQuestion tells whether a question id is one of the sizing questions (a closed list).
func IsSizeQuestion(id string) bool {
	for _, x := range SizeQuestionIDs {
		if x == id {
			return true
		}
	}
	return false
}

// EffectiveBudget is the limit the budget check applies to a phase: the budget for the
// size, or the questions already asked when an older project was migrated, if more.
func (s *State) EffectiveBudget(phase string) int {
	return max(Budget(s.Size), s.LegacyAsked[phase])
}

// Asked counts the questions already asked in a phase. Assumptions and
// follow-up rounds are free.
func (s *State) Asked(phase string) int {
	n := 0
	for _, a := range s.Answers {
		if a.Phase == phase && a.Source != SourceAssumption && a.Type != "assumption" && !a.Followup && !IsSizeQuestion(a.ID) {
			n++
		}
	}
	return n
}

// Remaining is how many more questions a phase may ask.
func (s *State) Remaining(phase string) int {
	r := Budget(s.Size) - s.Asked(phase)
	if r < 0 {
		return 0
	}
	return r
}

func (s *State) FindAnswer(id string) (int, *Answer) {
	for i := range s.Answers {
		if s.Answers[i].ID == id {
			return i, &s.Answers[i]
		}
	}
	return -1, nil
}

// SetAnswer inserts or replaces an answer, keeping the order of first answer.
func (s *State) SetAnswer(a Answer) {
	if a.At == "" {
		a.At = Now()
	}
	if a.Source != SourceDelegated || a.Value != nil {
		var q *Question
		for i := range s.Queue {
			if s.Queue[i].ID == a.ID {
				q = &s.Queue[i]
			}
		}
		if DetectsPersonalData(q, a.Value) {
			s.PersonalData = true
		}
	}
	if i, _ := s.FindAnswer(a.ID); i >= 0 {
		s.Answers[i] = a
		return
	}
	s.Answers = append(s.Answers, a)
}

// NextQuestion returns the first queued question without an answer.
func (s *State) NextQuestion() *Question {
	for i := range s.Queue {
		if _, a := s.FindAnswer(s.Queue[i].ID); a == nil {
			return &s.Queue[i]
		}
	}
	return nil
}

// Unanswered lists queued questions that still have no answer.
func (s *State) Unanswered() []Question {
	var out []Question
	for _, q := range s.Queue {
		if _, a := s.FindAnswer(q.ID); a == nil {
			out = append(out, q)
		}
	}
	return out
}

// Pending lists delegated answers where the agent has not chosen a value yet.
func (s *State) UnresolvedDelegations() []string {
	var ids []string
	for _, a := range s.Answers {
		if a.Source == SourceDelegated && a.Value == nil {
			ids = append(ids, a.ID)
		}
	}
	sort.Strings(ids)
	return ids
}

// OpenPhase moves to the next phase only if the previous one is approved.
func (s *State) OpenPhase(p string) error {
	idx := -1
	for i, d := range DocPhases {
		if d == p {
			idx = i
		}
	}
	if idx < 0 {
		return fmt.Errorf("unknown phase %q", p)
	}
	if idx > 0 {
		prev := DocPhases[idx-1]
		if s.Phases[prev].Status != StatusApproved {
			return fmt.Errorf("phase %s cannot open: %s is not approved yet (no phase can be skipped)", p, prev)
		}
	}
	if s.Phases[p].Status == StatusLocked {
		s.Phases[p].Status = StatusOpen
	}
	s.Phase = p
	return nil
}

// AllApproved reports whether the four documents are approved.
func (s *State) AllApproved() bool {
	for _, p := range DocPhases {
		if s.Phases[p].Status != StatusApproved {
			return false
		}
	}
	return true
}

// ValidationError says why a question or answer was refused, with a reason
// code the agent can act on (missing-analogy, answer-too-long...).
type ValidationError struct{ Reason, Msg string }

func (e *ValidationError) Error() string { return e.Msg }

func invalid(reason, f string, a ...any) error {
	return &ValidationError{reason, fmt.Sprintf(f, a...)}
}

// Validate checks a question before it is shown (SwR-018, SwR-019).
func (q *Question) Validate() error {
	if q.ID == "" || q.Text == "" {
		return invalid("invalid-question", "question needs an id and a text")
	}
	if strings.HasPrefix(q.ID, "size-") && !IsSizeQuestion(q.ID) {
		return invalid("invalid-question", "question %s: the size- prefix is reserved for the six sizing questions (%s)", q.ID, strings.Join(SizeQuestionIDs, ", "))
	}
	if IsSizeQuestion(q.ID) && q.Phase != "" && q.Phase != "brs" {
		return invalid("invalid-question", "question %s: sizing questions belong to the BRS only", q.ID)
	}
	switch q.Type {
	case "single", "multi":
		if len(q.Options) < 2 {
			return invalid("invalid-question", "question %s: %s needs at least two options", q.ID, q.Type)
		}
	case "scale":
		if q.Min == 0 && q.Max == 0 {
			q.Min, q.Max = 1, 5
		}
		if q.Max <= q.Min || q.Max-q.Min > 10 {
			return invalid("invalid-question", "question %s: scale needs min < max and at most 11 steps", q.ID)
		}
	case "points":
		if len(q.Options) < 2 {
			return invalid("invalid-question", "question %s: points needs at least two options", q.ID)
		}
		if q.Points == 0 {
			q.Points = 10
		}
	case "short", "assumption":
	default:
		return invalid("invalid-question-type", "question %s: type must be single, multi, scale, points or short (or assumption to approve something already decided)", q.ID)
	}
	if q.Technical && (q.Analogy == "" || q.Why == "") {
		return invalid("missing-analogy", "question %s uses a technical term: add an analogy and a sentence on why the decision matters", q.ID)
	}
	if len([]rune(q.Text)) > 400 {
		return invalid("question-too-long", "question %s is too long; keep one idea per question", q.ID)
	}
	return nil
}

var negative = regexp.MustCompile(`(?i)^\s*(no|nope|none|ninguno|ninguna|non|nein|false)\b`)
var personalWords = regexp.MustCompile(`(?i)\b(e-?mails?|correos?|tel[eé]fonos?|phones?|direcci[oó]n|address(es)?|nombres? completos?|full names?|tarjetas?|cards?|salud|health|medical|m[eé]dic[oa]s?|dni|c[eé]dula|passport|pasaporte|contrase[ñn]as?|passwords?|clientes|customers|pacientes|patients|datos personales|personal data)\b`)

// DetectsPersonalData tells whether an answer says the product keeps personal
// data. A question tagged personalData counts any answer that is not a "no";
// otherwise a few plain words in a text answer are enough.
func DetectsPersonalData(q *Question, v any) bool {
	var text string
	switch x := v.(type) {
	case string:
		text = x
	case []string:
		text = strings.Join(x, " ")
	case []any:
		for _, e := range x {
			if t, ok := e.(string); ok {
				text += t + " "
			}
		}
	case bool:
		return x && q != nil && q.PersonalData
	}
	if text == "" || negative.MatchString(text) {
		return false
	}
	if q != nil && q.PersonalData {
		return true
	}
	return personalWords.MatchString(text)
}
