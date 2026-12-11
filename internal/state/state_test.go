package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResumeKeepsAnswers(t *testing.T) { // StR-07
	dir := t.TempDir()
	if _, err := Init(dir); err != nil {
		t.Fatal(err)
	}
	_, err := Update(dir, func(s *State) error {
		s.Queue = []Question{{ID: "q1", Text: "a", Type: "short"}, {ID: "q2", Text: "b", Type: "short"}}
		s.SetAnswer(Answer{ID: "q1", Phase: "strs", Type: "short", Value: "x", Source: SourceUser, Via: ModeChat})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir) // "another day"
	if err != nil {
		t.Fatal(err)
	}
	if q := s.NextQuestion(); q == nil || q.ID != "q2" {
		t.Fatalf("expected to resume at q2, got %+v", q)
	}
	if _, a := s.FindAnswer("q1"); a == nil || a.Value != "x" {
		t.Fatal("previous answer lost")
	}
}

func TestBackupRecoversDamagedFile(t *testing.T) { // StR-19
	dir := t.TempDir()
	if _, err := Init(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(dir, func(s *State) error { s.Project = "demo"; return nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(dir, func(s *State) error { s.Language = "es"; return nil }); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(Path(dir), []byte("{broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatalf("backup should have saved the state: %v", err)
	}
	if s.Project != "demo" {
		t.Fatalf("unexpected recovered state %+v", s)
	}
}

func TestPhasesCannotBeSkipped(t *testing.T) {
	s := New()
	if err := s.OpenPhase("syrs"); err == nil {
		t.Fatal("syrs must not open before strs is approved")
	}
	s.Phases["brs"].Status = StatusApproved
	if err := s.OpenPhase("strs"); err != nil {
		t.Fatal(err)
	}
}

func TestBudgetCountsQuestionsNotAssumptions(t *testing.T) {
	s := New()
	s.Size = "small"
	for i := 0; i < 7; i++ {
		s.SetAnswer(Answer{ID: string(rune('a' + i)), Phase: "brs", Type: "short", Source: SourceUser})
	}
	s.SetAnswer(Answer{ID: "z", Phase: "brs", Type: "assumption", Source: SourceAssumption})
	if s.Asked("brs") != 7 || s.Remaining("brs") != 0 {
		t.Fatalf("asked=%d remaining=%d", s.Asked("brs"), s.Remaining("brs"))
	}
}

func TestQuestionValidation(t *testing.T) { // StR-04, StR-05
	bad := []Question{
		{ID: "a", Text: "t", Type: "essay"},
		{ID: "b", Text: "t", Type: "single", Options: []Option{{Value: "x", Label: "x"}}},
		{ID: "c", Text: "t", Type: "short", Technical: true},
	}
	for _, q := range bad {
		if q.Validate() == nil {
			t.Errorf("question %s should be rejected", q.ID)
		}
	}
	ok := Question{ID: "d", Text: "t", Type: "short", Technical: true, Why: "w", Analogy: "like a key"}
	if err := ok.Validate(); err != nil {
		t.Fatal(err)
	}
	_ = filepath.Join
}
