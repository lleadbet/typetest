package engine

import (
	"testing"
	"time"
)

// TestSubmitWord verifies that SubmitWord correctly records correct and
// incorrect words and returns true only on the last word.
func TestSubmitWord(t *testing.T) {
	words := []string{"hello", "world"}
	s := NewTestState(words)
	s.StartTimer()

	// Type the first word correctly.
	for _, ch := range "hello" {
		s.AppendChar(ch)
	}
	done := s.SubmitWord()
	if done {
		t.Fatal("expected SubmitWord to return false after first word")
	}
	if len(s.Typed) != 1 {
		t.Fatalf("expected 1 typed word, got %d", len(s.Typed))
	}
	if !s.Typed[0].Correct {
		t.Errorf("expected first word to be correct")
	}

	// Type the second word incorrectly.
	for _, ch := range "wrold" {
		s.AppendChar(ch)
	}
	done = s.SubmitWord()
	if !done {
		t.Fatal("expected SubmitWord to return true after last word")
	}
	if !s.Finished {
		t.Error("expected test to be marked as finished")
	}
	if s.Typed[1].Correct {
		t.Errorf("expected second word to be incorrect")
	}
}

// TestDeleteChar verifies that DeleteChar removes the last character and is a
// no-op on an empty buffer.
func TestDeleteChar(t *testing.T) {
	s := NewTestState([]string{"test"})

	// No-op on empty buffer.
	s.DeleteChar()
	if string(s.CurrentInput) != "" {
		t.Errorf("expected empty input, got %q", s.CurrentInput)
	}

	s.AppendChar('a')
	s.AppendChar('b')
	s.DeleteChar()
	if string(s.CurrentInput) != "a" {
		t.Errorf("expected %q, got %q", "a", s.CurrentInput)
	}
}

// TestNetWPM checks that NetWPM returns 0 before the test starts, and returns
// a reasonable value after a correct word is submitted.
func TestNetWPM(t *testing.T) {
	// 1. Use two words. The first word ("hello") will count as 6 chars (5 + 1 space).
	s := NewTestState([]string{"hello", "world"})

	if s.NetWPM() != 0 {
		t.Errorf("expected 0 WPM before start, got %f", s.NetWPM())
	}

	s.Started = true
	s.StartTime = time.Now().Add(-1 * time.Minute)

	// 2. Submit the first word.
	for _, ch := range "hello" {
		s.AppendChar(ch)
	}
	s.SubmitWord()

	// 3. Calculation: (5 chars + 1 space) / 5 / 1 minute = 1.2 WPM.
	wpm := s.NetWPM()

	// We check for 1.15 to 1.25 to account for the microsecond timing jitter
	// that happens between StartTime and the calculation.
	if wpm < 1.15 || wpm > 1.25 {
		t.Errorf("expected WPM near 1.2, got %f", wpm)
	}
}

// TestErrorRate verifies the error rate calculation.
func TestErrorRate(t *testing.T) {
	words := []string{"one", "two", "three", "four"}
	s := NewTestState(words)
	s.Started = true
	s.StartTime = time.Now().Add(-1 * time.Minute)

	// Submit two correct, two incorrect.
	submitWord := func(input string) {
		s.CurrentInput = []rune(input)
		s.SubmitWord()
	}

	submitWord("one")
	submitWord("two")
	submitWord("wrong")
	submitWord("nope")

	rate := s.ErrorRate()
	// 2 incorrect out of 4 = 50%.
	if rate != 50.0 {
		t.Errorf("expected error rate 50.0, got %f", rate)
	}
}

// TestWPMHistory verifies that WPMHistory returns one entry per submitted word.
func TestWPMHistory(t *testing.T) {
	words := []string{"a", "b", "c"}
	s := NewTestState(words)
	s.Started = true
	s.StartTime = time.Now().Add(-1 * time.Minute)

	s.CurrentInput = []rune("a")
	s.SubmitWord()
	s.CurrentInput = []rune("b")
	s.SubmitWord()
	s.CurrentInput = []rune("c")
	s.SubmitWord()

	history := s.WPMHistory()
	if len(history) != 3 {
		t.Errorf("expected 3 history entries, got %d", len(history))
	}
}
