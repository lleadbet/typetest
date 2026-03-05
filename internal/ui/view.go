package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View is the Bubbletea view function. It returns the full string that will be
// rendered to the terminal on each update.
func (m Model) View() string {
	switch m.state {
	case stateIdle:
		return m.viewIdle()
	case stateTyping:
		return m.viewTyping()
	case stateResults:
		return m.viewResults()
	}
	return ""
}

// termSize returns the terminal dimensions with safe fallbacks for the brief
// window before the first tea.WindowSizeMsg is received.
func (m Model) termSize() (w, h int) {
	w, h = m.width, m.height
	if w == 0 {
		w = 80
	}
	if h == 0 {
		h = 24
	}
	return
}

// viewIdle renders the welcome screen as a centered bordered panel.
func (m Model) viewIdle() string {
	w, h := m.termSize()

	title := m.styles.header.Render("typetest")
	subtitle := m.styles.dim.Render("a fully offline typing test")

	// Build word count selector buttons.
	counts := []int{25, 50, 100}
	buttons := make([]string, len(counts))
	for i, c := range counts {
		label := strconv.Itoa(c)
		if c == m.wordCount {
			buttons[i] = m.styles.wordCountActive.Render(label)
		} else {
			buttons[i] = m.styles.wordCountInactive.Render(label)
		}
	}
	selector := lipgloss.JoinHorizontal(lipgloss.Center, buttons...)

	// Help line under the selector.
	help := m.styles.dim.Render("enter: start   tab / arrow keys: words   q: quit")

	inner := strings.Join([]string{
		title,
		subtitle,
		"",
		selector,
		"",
		help,
	}, "\n")

	box := m.styles.panel.Render(inner)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, box)
}

// viewTyping renders the active test screen. Three rows of words are shown at
// a time; the window slides forward as the user finishes each row, keeping the
// active row centered. WPM is displayed above the grid and scrolls off with it.
func (m Model) viewTyping() string {
	if m.test == nil {
		return ""
	}

	w, h := m.termSize()

	wpmLine := m.renderWPMLine(w)
	wordGrid := m.renderWordGrid()
	help := m.styles.dim.Render("esc: cancel")

	// Use left-edge horizontal alignment so the word grid fills the terminal
	// width naturally. Center vertically to float the block in the screen.
	content := strings.Join([]string{
		wpmLine,
		"",
		wordGrid,
		"",
		help,
	}, "\n")

	return lipgloss.Place(w, h, lipgloss.Left, lipgloss.Center, content)
}

// renderWPMLine produces a single centered line showing live WPM, or a hint
// before the user has started typing.
func (m Model) renderWPMLine(w int) string {
	if m.test == nil {
		return ""
	}

	var text string
	if !m.test.Started {
		text = m.styles.dim.Render("start typing to begin")
	} else {
		wpm := m.test.NetWPM()
		text = m.styles.wpmLive.Render(fmt.Sprintf("%.0f WPM", wpm))
	}

	return lipgloss.NewStyle().Width(w).Align(lipgloss.Center).Render(text)
}

// renderWordGrid renders a 3-row sliding window of words centred on the row
// that contains the word currently being typed. As the user finishes each row
// the window advances so the active row is always in the middle, giving the
// appearance of the text scrolling upward into view.
//
// Color key:
//   - bright green:  correctly submitted word
//   - bright red:    incorrectly submitted word
//   - yellow bg:     cursor position inside the current word
//   - green/red per char: already-typed portion of current word
//   - faint:         words not yet reached
func (m Model) renderWordGrid() string {
	if m.test == nil {
		return ""
	}

	w, _ := m.termSize()
	words := m.test.Words
	currentIdx := m.test.CurrentIdx
	input := m.test.CurrentInput
	typed := m.test.Typed

	// 1. DYNAMIC SEPARATOR
	// In large mode, we need a wider gap between words (3 spaces)
	// so it doesn't smush into the 1-space gap between characters.
	separator := " "
	if m.textScale > 1 {
		separator = "   "
	}
	sepWidth := lipgloss.Width(separator)

	// 2. CHUNK WORDS INTO ROWS
	limit := w - 6
	var allRows [][]int
	var currentRow []int
	currentRowWidth := 0

	for i, word := range words {
		displayWord := m.expandForDisplay(word)
		// Calculate width including the wider separator
		wordWidth := lipgloss.Width(displayWord) + sepWidth

		if currentRowWidth+wordWidth > limit && len(currentRow) > 0 {
			allRows = append(allRows, currentRow)
			currentRow = []int{}
			currentRowWidth = 0
		}
		currentRow = append(currentRow, i)
		currentRowWidth += wordWidth
	}
	allRows = append(allRows, currentRow)

	// 3. FIND ACTIVE ROW (Same as before)
	activeRowIdx := 0
	for i, row := range allRows {
		for _, wordIdx := range row {
			if wordIdx == currentIdx {
				activeRowIdx = i
				break
			}
		}
	}

	// 4. RENDER 3-ROW WINDOW
	viewIndices := []int{activeRowIdx - 1, activeRowIdx, activeRowIdx + 1}
	var renderedRows []string

	for _, rowIdx := range viewIndices {
		if rowIdx < 0 || rowIdx >= len(allRows) {
			renderedRows = append(renderedRows, lipgloss.NewStyle().Height(1).Render(""))
			continue
		}

		var renderedWords []string
		for _, wordIdx := range allRows[rowIdx] {
			word := words[wordIdx]
			switch {
			case wordIdx < currentIdx:
				display := m.expandForDisplay(word)
				if typed[wordIdx].Correct {
					renderedWords = append(renderedWords, m.styles.correct.Render(display))
				} else {
					renderedWords = append(renderedWords, m.styles.incorrect.Render(display))
				}
			case wordIdx == currentIdx:
				renderedWords = append(renderedWords, m.renderCurrentWord(word, string(input)))
			default:
				renderedWords = append(renderedWords, m.styles.upcoming.Render(m.expandForDisplay(word)))
			}
		}

		// Use the dynamic separator here
		rowLine := strings.Join(renderedWords, separator)

		renderedRows = append(renderedRows, lipgloss.NewStyle().
			Width(w).
			Align(lipgloss.Center).
			Height(1).
			Render(rowLine))
	}

	return strings.Join(renderedRows, "\n")
}

// renderCurrentWord colors each character of the word the user is currently typing.
func (m Model) renderCurrentWord(word, input string) string {
	wordRunes := []rune(word)
	inputRunes := []rune(input)

	var out strings.Builder

	for i, ch := range wordRunes {
		switch {
		case i < len(inputRunes):
			if inputRunes[i] == ch {
				out.WriteString(m.styles.correct.Render(string(ch)))
			} else {
				out.WriteString(m.styles.incorrect.Render(string(ch)))
			}

		case i == len(inputRunes):
			// Cursor: the next character to type gets a filled yellow background.
			out.WriteString(m.styles.cursor.Render(string(ch)))

		default:
			out.WriteString(string(ch))
		}

		// In large text mode, insert a plain space between characters.
		if m.textScale > 1 && i < len(wordRunes)-1 {
			out.WriteString(" ")
		}
	}

	// Overshoot: the user typed more characters than the word contains.
	// Show the extras in red so they know to backspace.
	if len(inputRunes) > len(wordRunes) {
		for _, ch := range inputRunes[len(wordRunes):] {
			// Always add a space before every extra character in Large Mode
			if m.textScale > 1 {
				out.WriteString(" ")
			}
			out.WriteString(m.styles.incorrect.Render(string(ch)))
		}
	}

	return out.String()
}

// expandForDisplay inserts a plain space between every character of a word
// when large text mode is active. This is used for completed and upcoming words
// where per-character coloring is not needed.
func (m Model) expandForDisplay(word string) string {
	if m.textScale <= 1 || len(word) <= 1 {
		return word
	}

	var b strings.Builder
	b.Grow(len(word) * 2)

	for i, r := range word {
		if i > 0 {
			b.WriteByte(' ')
		}
		b.WriteRune(r)
	}
	return b.String()
}
