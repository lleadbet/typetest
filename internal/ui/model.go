// Package ui contains the Bubbletea model, update logic, and view rendering
// for the typetest terminal UI.
package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/lleadbet/typetest/internal/engine"
)

// appState represents which screen is currently displayed.
type appState int

const (
	stateIdle    appState = iota // welcome screen before a test starts
	stateTyping                  // active typing test
	stateResults                 // results and chart after test completes
)

// Color palette. Using ANSI 256-color codes ensures compatibility with
// terminals that lack true-color support (common on embedded hardware).
const (
	colorYellow = lipgloss.Color("11")  // accent: active selections, WPM, cursor
	colorGreen  = lipgloss.Color("10")  // correct characters and words
	colorRed    = lipgloss.Color("9")   // incorrect characters and words
	colorCyan   = lipgloss.Color("14")  // chart and secondary highlights
	colorBlack  = lipgloss.Color("0")   // used as foreground on bright backgrounds
	colorGray   = lipgloss.Color("240") // border and panel outlines
)

// styles holds every lipgloss style used in the UI. Defining them once in
// NewModel and passing them through the Model avoids recreating them on every
// render cycle.
type styles struct {
	// Word states during a test.
	correct   lipgloss.Style // correctly typed characters or words
	incorrect lipgloss.Style // incorrectly typed characters or words
	cursor    lipgloss.Style // character immediately under the cursor (yellow bg)
	upcoming  lipgloss.Style // words not yet reached

	// General purpose.
	dim    lipgloss.Style // help text and secondary information
	accent lipgloss.Style // yellow foreground for highlighted values

	// Headers and titles.
	header lipgloss.Style // screen titles ("typetest", "Results")

	// Idle screen word count selector.
	wordCountActive   lipgloss.Style // the currently selected word count button
	wordCountInactive lipgloss.Style // unselected word count buttons

	// Results screen statistics.
	statLabel lipgloss.Style // label text ("net WPM:", "error rate:")
	statValue lipgloss.Style // numeric value, bold yellow

	// Live WPM shown during the test.
	wpmLive lipgloss.Style

	// Chart output.
	chart lipgloss.Style

	// Bordered panel container used on idle and results screens.
	panel lipgloss.Style
}

// Model is the Bubbletea application model. It is a value type (not a pointer)
// as required by the Bubbletea framework: the Update method receives a copy and
// returns a modified copy.
type Model struct {
	// state controls which screen is rendered and which keys are active.
	state appState

	// wordCount is the number of words for the next test. It can be changed
	// on the idle screen with Tab, Left arrow, or Right arrow.
	wordCount int

	// wordsPerRow is a baseline for the word grid display. The actual value
	// used at render time is computed dynamically from the terminal width.
	wordsPerRow int

	// textScale controls how text is rendered. 1 = normal, 2 = large (a space
	// is inserted between every character to simulate larger text).
	textScale int

	// allWords is the full loaded word list. It is used each time a new test
	// starts so SelectWords can draw a fresh random sample.
	allWords []string

	// test holds all state for the currently active (or just completed) test.
	// It is nil when the app is on the idle screen.
	test *engine.TestState

	// width and height are updated whenever the terminal is resized.
	width  int
	height int

	// styles holds the pre-built lipgloss styles for this model.
	styles styles
}

// NewModel constructs the initial Model. words is the full word pool loaded
// at startup. wordCount and wordsPerRow come from the CLI flags or config file.
// textScale is 1 for normal text or 2 for large text (spaces between chars).
func NewModel(words []string, wordCount, wordsPerRow, textScale int) *Model {
	return &Model{
		state:       stateIdle,
		wordCount:   wordCount,
		wordsPerRow: wordsPerRow,
		textScale:   textScale,
		allWords:    words,
		styles:      initStyles(),
	}
}

// initStyles builds all lipgloss styles used by the UI.
func initStyles() styles {
	return styles{
		correct:   lipgloss.NewStyle().Foreground(colorGreen),
		incorrect: lipgloss.NewStyle().Foreground(colorRed),

		cursor: lipgloss.NewStyle().
			Background(colorYellow).
			Foreground(colorBlack).
			Bold(true),

		upcoming: lipgloss.NewStyle().Faint(true),
		dim:      lipgloss.NewStyle().Faint(true),
		accent:   lipgloss.NewStyle().Foreground(colorYellow),

		header: lipgloss.NewStyle().
			Bold(true).
			Foreground(colorYellow),

		wordCountActive: lipgloss.NewStyle().
			Background(colorYellow).
			Foreground(colorBlack).
			Bold(true).
			Padding(0, 2),

		wordCountInactive: lipgloss.NewStyle().
			Faint(true).
			Padding(0, 2),

		statLabel: lipgloss.NewStyle().Faint(true),
		statValue: lipgloss.NewStyle().Bold(true).Foreground(colorYellow),

		wpmLive: lipgloss.NewStyle().Bold(true).Foreground(colorYellow),

		chart: lipgloss.NewStyle().Foreground(colorCyan),

		panel: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(colorGray).
			Padding(1, 4),
	}
}

// Init satisfies the tea.Model interface. No initial commands are needed.
func (m Model) Init() tea.Cmd {
	return nil
}
