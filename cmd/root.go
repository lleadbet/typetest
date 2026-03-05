// Package cmd defines the CLI commands for typetest using Cobra and Viper.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// rootCmd is the top-level Cobra command. When no subcommand is given,
// it runs the test command directly so users can type `typetest` to start.
var rootCmd = &cobra.Command{
	Use:   "typetest",
	Short: "A fully offline typing speed test for your terminal",
	Long: `typetest is a self-contained terminal UI for measuring typing speed.
Run it on its own to start a test with the default settings, or use flags
to customize the word count. Press Tab on the welcome screen to cycle
through word counts, and Enter to begin.`,
	// RunE is set below after testCmd is registered.
}

// Execute is the entry point called from main.go. It runs the root command
// and exits with a non-zero code on any error.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Register persistent flags so they work with any subcommand.
	rootCmd.PersistentFlags().IntP(
		"words", "w", 50,
		"number of words for the test (25, 50, or 100)",
	)
	rootCmd.PersistentFlags().Int(
		"words-per-row", 10,
		"how many words to display per row in the typing area",
	)
	rootCmd.PersistentFlags().Bool(
		"large", false,
		"increase text size by spacing out characters (useful on high-DPI displays)",
	)

	// Bind the flags to Viper so the config file can provide defaults.
	_ = viper.BindPFlag("words", rootCmd.PersistentFlags().Lookup("words"))
	_ = viper.BindPFlag("words_per_row", rootCmd.PersistentFlags().Lookup("words-per-row"))
	_ = viper.BindPFlag("large", rootCmd.PersistentFlags().Lookup("large"))

	// Load config before any command runs.
	cobra.OnInitialize(initConfig)

	// Register sub-commands.
	testCmd := newTestCmd()
	rootCmd.AddCommand(testCmd)

	// Make `typetest` (with no subcommand) behave the same as `typetest test`.
	rootCmd.RunE = testCmd.RunE
}

// initConfig sets Viper defaults and attempts to load the user config file at
// ~/.config/typetest/config.yaml. A missing config file is not treated as an
// error; built-in defaults apply in that case.
func initConfig() {
	viper.SetDefault("words", 50)
	viper.SetDefault("words_per_row", 10)
	viper.SetDefault("large", false)

	home, err := os.UserHomeDir()
	if err == nil {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(filepath.Join(home, ".config", "typetest"))
		viper.AddConfigPath(".")
	}

	if err := viper.ReadInConfig(); err != nil {
		// A missing config file is expected for first-time users.
		var notFound viper.ConfigFileNotFoundError
		if !errors.As(err, &notFound) {
			fmt.Fprintln(os.Stderr, "warning: could not read config:", err)
		}
	}
}
