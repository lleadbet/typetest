// Package engine contains the core logic for the typing test: word loading,
// random word selection, and test state management.
package engine

import (
	_ "embed"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// top1000Data is the embedded word list. The file is compiled directly into
// the binary, so no external files are needed at runtime.
//
//go:embed wordlist.txt
var wordlist string

// LoadWords parses the embedded word list and returns all words as a slice.
// Words are one per line; blank lines are ignored.
func LoadWords() ([]string, error) {
	lines := strings.Split(wordlist, "\n")

	words := make([]string, 0, len(lines))
	for _, line := range lines {
		word := strings.TrimSpace(line)
		if word != "" {
			words = append(words, word)
		}
	}

	if len(words) == 0 {
		return nil, fmt.Errorf("word list is empty")
	}

	return words, nil
}

// SelectWords randomly picks n words from the provided list. Words may be repeated.
func SelectWords(words []string, n int) []string {
	// Use a time-seeded source so each test gets a different word order.
	src := rand.New(rand.NewSource(time.Now().UnixNano()))

	selected := make([]string, n)
	for i := range selected {
		selected[i] = words[src.Intn(len(words))]
	}
	return selected
}
