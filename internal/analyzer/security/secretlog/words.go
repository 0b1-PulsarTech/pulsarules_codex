package secretlog

import (
	"slices"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
)

func splitWords(name string) []string {
	parts := identwords.SplitLiteralLower(name)
	words := make([]string, 0, len(parts))
	for _, word := range parts {
		words = append(words, digitRuns(word)...)
	}
	return words
}

func digitRuns(word string) []string {
	var runs []string
	start := 0
	wasDigit := false
	for idx, char := range word {
		isDigit := unicode.IsDigit(char)
		if idx > 0 && isDigit != wasDigit {
			runs = append(runs, word[start:idx])
			start = idx
		}
		wasDigit = isDigit
	}
	return append(runs, word[start:])
}

func isSecretName(name string) bool {
	words := splitWords(name)
	if slices.ContainsFunc(words, isBenignWord) {
		return false
	}
	if slices.ContainsFunc(words, isSecretWord) {
		return true
	}
	for idx := 1; idx < len(words); idx++ {
		if words[idx] == "key" && isKeyQualifier(words[idx-1]) {
			return true
		}
	}
	return false
}

func isSecretWord(word string) bool {
	switch word {
	case "token", "secret", "secrets", "password", "passwords", "passwd", "passphrase", "apikey":
		return true
	}
	return false
}

func isKeyQualifier(word string) bool {
	switch word {
	case "api", "private", "access", "secret":
		return true
	}
	return false
}

func isBenignWord(word string) bool {
	switch word {
	case "count", "len", "length", "size", "max", "min", "kind", "type", "name", "path",
		"file", "id", "ttl", "expiry", "expires", "ok", "present", "found", "exists",
		"enabled", "valid", "next", "page", "url", "endpoint", "policy":
		return true
	}
	return false
}
