package denylist

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
)

type matcher struct {
	tokens  [][]string
	allowed []string
}

func newMatcher(tokens, allowed []string) matcher {
	phrases := make([][]string, 0, len(tokens))
	for _, token := range tokens {
		if words := identwords.SplitLiteralLower(token); len(words) > 0 {
			phrases = append(phrases, words)
		}
	}
	return matcher{tokens: phrases, allowed: allowed}
}

func (found matcher) hitFile(base string) (string, bool) {
	if slices.Contains(found.allowed, base) {
		return "", false
	}
	stem := strings.TrimSuffix(base, path.Ext(base))
	if stem == "" {
		stem = base
	}
	return found.hit(stem)
}

func (found matcher) hit(name string) (string, bool) {
	if slices.Contains(found.allowed, name) {
		return "", false
	}
	words := identwords.SplitLiteralLower(name)
	for _, phrase := range found.tokens {
		if containsRun(words, phrase) {
			return strings.Join(phrase, " "), true
		}
	}
	return "", false
}

func containsRun(words, phrase []string) bool {
	for start := 0; start+len(phrase) <= len(words); start++ {
		if slices.Equal(words[start:start+len(phrase)], phrase) {
			return true
		}
	}
	return false
}
