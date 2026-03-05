package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/lleadbet/typetest/internal/engine"
)

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)
	}

	return m, nil
}

// handleKey routes key events to the handler for whatever screen is active.
func (m *Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.state {
	case stateIdle:
		return m.handleIdleKey(msg)
	case stateTyping:
		return m.handleTypingKey(msg)
	case stateResults:
		return m.handleResultsKey(msg)
	}
	return m, nil
}

// handleIdleKey processes key events on the welcome screen.
func (m *Model) handleIdleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "enter":
		// Pick fresh words and start a new test.
		selected := engine.SelectWords(m.allWords, m.wordCount)
		m.test = engine.NewTestState(selected)
		m.state = stateTyping
		return m, nil

	case "tab", "right", "l":
		m.wordCount = stepWordCount(m.wordCount, 1)
		return m, nil

	case "left", "h":
		m.wordCount = stepWordCount(m.wordCount, -1)
		return m, nil
	}

	return m, nil
}

// handleTypingKey processes key events during an active test.
func (m *Model) handleTypingKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		m.test = nil
		m.state = stateIdle
		return m, nil

	case tea.KeyBackspace:
		m.test.DeleteChar()
		return m, nil

	case tea.KeySpace:
		// We don't want to AppendChar space, we want to submit.
		m.test.StartTimer()
		if m.test.SubmitWord() {
			m.state = stateResults
		}
		return m, nil

	case tea.KeyRunes:
		// Standard character input
		if len(msg.Runes) == 1 {
			m.test.StartTimer()
			m.test.AppendChar(msg.Runes[0])
		}
		return m, nil
	}

	return m, nil
}

// handleResultsKey processes key events on the results screen.
func (m *Model) handleResultsKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "enter":
		m.state = stateIdle
		m.test = nil
		return m, nil
	default:
		// Any other key does nothing. This gives the user a chance to review their results until they're ready to start a new test.
		return m, nil
	}
}

// StepWordCount moves forward (1) or backward (-1) through the cycle [25, 50, 100].
// If current is invalid, it returns the first element (forward) or last (backward).
func stepWordCount(current int, direction int) int {
	steps := []int{25, 50, 100}
	n := len(steps)

	for i, v := range steps {
		if v == current {
			// Add n before modulo to handle negative wrapping correctly
			index := (i + direction + n) % n
			return steps[index]
		}
	}

	if direction >= 0 {
		return steps[0]
	}
	return steps[n-1]
}
