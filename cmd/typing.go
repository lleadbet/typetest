package cmd

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/lleadbet/typetest/internal/engine"
	"github.com/lleadbet/typetest/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// validWordCounts lists the word counts that the test command accepts.
var validWordCounts = map[int]bool{25: true, 50: true, 100: true}

// newTestCmd returns the Cobra command for the "test" subcommand.
func newTestCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "test",
		Short: "Start a typing test",
		Long: `Start a typing test in the terminal. Type the displayed words
as quickly and accurately as possible. Press Space to submit each word.
Results are shown after the last word is submitted.`,
		RunE: runTest,
	}
}

// runTest loads the word list, builds the Bubbletea model, and starts the TUI.
func runTest(_ *cobra.Command, _ []string) error {
	wordCount := viper.GetInt("words")
	wordsPerRow := viper.GetInt("words_per_row")
	large := viper.GetBool("large")

	if !validWordCounts[wordCount] {
		return fmt.Errorf("invalid word count %d: must be 25, 50, or 100", wordCount)
	}

	allWords, err := engine.LoadWords()
	if err != nil {
		return fmt.Errorf("loading word list: %w", err)
	}

	textScale := 1
	if large {
		textScale = 2
	}

	model := ui.NewModel(allWords, wordCount, wordsPerRow, textScale)

	// WithAltScreen switches to the terminal's alternate buffer so the test UI
	// does not mix with the user's shell history.
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("running UI: %w", err)
	}

	return nil
}
