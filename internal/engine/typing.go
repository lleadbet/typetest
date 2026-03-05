package engine

import (
	"strings"
	"time"
)

// TypedWord records the outcome of a single completed word during a test.
type TypedWord struct {
	// Expected is the word the user was supposed to type.
	Expected string
	// Actual is what the user actually typed before pressing space.
	Actual string
	// Correct is true when Actual exactly matches Expected.
	Correct bool
	// WPMAtPoint is the net WPM calculated at the moment this word was submitted.
	// Storing this on every word gives us the data needed for the WPM-over-time chart.
	WPMAtPoint float64
}

// TestState holds all mutable data for a single typing test session.
// It is created fresh each time the user starts a test.
type TestState struct {
	// Words is the list of words the user must type, in order.
	Words []string
	// CurrentIdx is the index of the word currently being typed.
	CurrentIdx int
	// CurrentInput is what the user has typed so far for the current word.
	CurrentInput []rune
	// Typed holds the result of every completed word.
	Typed []TypedWord
	// StartTime is set on the first keypress so idle time is not counted.
	StartTime time.Time
	// EndTime is set when the last word is submitted.
	EndTime time.Time
	// Started is true after the user has pressed their first key.
	Started bool
	// Finished is true after the user has submitted the last word.
	Finished bool

	totalCorrectChars int
	totalChars        int
}

// NewTestState initializes a TestState for the given word list.
func NewTestState(words []string) *TestState {
	return &TestState{
		Words:        words,
		Typed:        make([]TypedWord, 0, len(words)),
		CurrentInput: make([]rune, 0, 20),
	}
}

// StartTimer records the test start time on the first call if needed.
func (s *TestState) StartTimer() {
	if !s.Started {
		s.Started = true
		s.StartTime = time.Now()
	}
}

// AppendChar adds a single character to the current input buffer.
func (s *TestState) AppendChar(ch rune) {
	s.CurrentInput = append(s.CurrentInput, ch)
}

// DeleteChar removes the last character from the current input buffer.
func (s *TestState) DeleteChar() {
	if len(s.CurrentInput) > 0 {
		s.CurrentInput = s.CurrentInput[:len(s.CurrentInput)-1]
	}
}

// SubmitWord finalizes the current word: it compares the input against the
// expected word, records the result, advances to the next word, and snaps
// the current net WPM. It returns true when the last word has been submitted.
func (s *TestState) SubmitWord() bool {
	// Compare the user's input to the expected word, ignoring case.
	// Record the result along with the net WPM at this point in time.
	expected := s.Words[s.CurrentIdx]
	actual := string(s.CurrentInput)
	correct := strings.EqualFold(actual, expected)

	// Don't count a trailing space for the final word
	spaceCharge := 1
	if s.CurrentIdx == len(s.Words)-1 {
		spaceCharge = 0
	}

	if correct {
		s.totalCorrectChars += len(expected) + spaceCharge
	}

	s.totalChars += len(actual) + spaceCharge
	s.Typed = append(s.Typed, TypedWord{
		Expected:   expected,
		Actual:     actual,
		Correct:    correct,
		WPMAtPoint: s.NetWPM(),
	})

	s.CurrentIdx++
	s.CurrentInput = s.CurrentInput[:0] // reset input buffer for next word

	if s.CurrentIdx >= len(s.Words) {
		s.Finished = true
		s.EndTime = time.Now()
		return true
	}

	return false
}

// ElapsedMinutes returns the number of minutes that have passed since the test
// started. Returns 0 if the test has not been started yet.
func (s *TestState) ElapsedMinutes() float64 {
	if !s.Started {
		return 0
	}
	end := s.EndTime
	if end.IsZero() {
		end = time.Now()
	}
	return end.Sub(s.StartTime).Minutes()
}

// NetWPM calculates the standard net WPM: only characters from correctly typed
// words count toward the score. A "word" is defined as 5 characters.
// Returns 0 if the test has not started or no time has elapsed.
func (s *TestState) NetWPM() float64 {
	elapsed := s.ElapsedMinutes()
	if elapsed == 0 {
		return 0
	}

	return float64(s.totalCorrectChars) / 5.0 / elapsed
}

// RawWPM calculates WPM counting all submitted characters, correct or not.
// This shows typing speed without penalizing for errors.
func (s *TestState) RawWPM() float64 {
	elapsed := s.ElapsedMinutes()
	if elapsed == 0 {
		return 0
	}

	return float64(s.totalChars) / 5.0 / elapsed
}

// ErrorRate returns the percentage of words that were typed incorrectly.
// Returns 0 if no words have been submitted.
func (s *TestState) ErrorRate() float64 {
	if len(s.Typed) == 0 {
		return 0
	}

	var incorrect int
	for _, tw := range s.Typed {
		if !tw.Correct {
			incorrect++
		}
	}

	return float64(incorrect) / float64(len(s.Typed)) * 100
}

// WPMHistory returns the net WPM value recorded at the completion of each word.
// This data is used to draw the WPM-over-time chart on the results screen.
func (s *TestState) WPMHistory() []float64 {
	history := make([]float64, len(s.Typed))
	for i, tw := range s.Typed {
		history[i] = tw.WPMAtPoint
	}
	return history
}
