package secretlog

import (
	"slices"
	"strings"
	"unicode"
)

func splitWords(name string) []string {
	var words []string
	runes := []rune(name)
	start := 0
	for idx := 1; idx <= len(runes); idx++ {
		if idx < len(runes) && !isBoundary(runes, idx) {
			continue
		}
		if word := strings.Trim(string(runes[start:idx]), "_-"); word != "" {
			words = append(words, strings.ToLower(word))
		}
		start = idx
	}
	return words
}

func isBoundary(runes []rune, idx int) bool {
	prev, cur := runes[idx-1], runes[idx]
	if cur == '_' || cur == '-' || prev == '_' || prev == '-' {
		return true
	}
	if unicode.IsDigit(prev) != unicode.IsDigit(cur) {
		return true
	}
	if unicode.IsLower(prev) && unicode.IsUpper(cur) {
		return true
	}
	next := idx + 1
	return unicode.IsUpper(prev) && unicode.IsUpper(cur) &&
		next < len(runes) && unicode.IsLower(runes[next])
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
