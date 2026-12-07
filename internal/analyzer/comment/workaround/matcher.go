package workaround

import (
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
)

type matcher struct {
	folded    wordmatch.Matcher
	exact     []string
	exactWord []wordmatch.Matcher
}

func newMatcher(phrases []string) matcher {
	var folded []string
	var found matcher
	for _, phrase := range phrases {
		if isAllCaps(phrase) {
			found.exact = append(found.exact, phrase)
			found.exactWord = append(found.exactWord, wordmatch.New([]string{phrase}))
			continue
		}
		folded = append(folded, phrase)
	}
	found.folded = wordmatch.New(folded)
	return found
}

func isAllCaps(phrase string) bool {
	hasLetter := false
	for _, char := range phrase {
		if unicode.IsLower(char) {
			return false
		}
		hasLetter = hasLetter || unicode.IsUpper(char)
	}
	return hasLetter
}

func (found matcher) find(text string) (string, bool) {
	if phrase, ok := found.folded.Find(text); ok {
		return phrase, true
	}
	for idx, phrase := range found.exact {
		if _, ok := found.exactWord[idx].Find(text); ok && strings.Contains(text, phrase) {
			return phrase, true
		}
	}
	return "", false
}
