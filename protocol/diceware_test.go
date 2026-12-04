package protocol

import (
	"strings"
	"testing"
)

func TestDicewareWordList(t *testing.T) {
	if len(wordList) != 7776 {
		t.Fatalf("word list has %d entries, want 7776", len(wordList))
	}
	seen := make(map[string]bool, len(wordList))
	for _, word := range wordList {
		if word == "" || word != strings.ToLower(word) || strings.ContainsAny(word, "- \t\r\n") || seen[word] {
			t.Errorf("invalid or duplicate word %q", word)
		}
		seen[word] = true
	}
	for _, count := range []int{1, 3, 6} {
		words := strings.Split(CreatePassphrase(count), "-")
		if len(words) != count {
			t.Errorf("got %d words, want %d", len(words), count)
		}
		for _, word := range words {
			if !seen[word] {
				t.Fatal("passphrase contains a word outside the Diceware list")
			}
		}
	}
}
