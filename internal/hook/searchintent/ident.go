package searchintent

import (
	"strings"
	"unicode"
)

type strength int

const (
	notSymbol strength = iota
	// plainWord is one Titlecase word: it may be a symbol or ordinary prose, so it only nudges.
	plainWord
	symbol
)

func symbolName(pattern string) string {
	name, _, _ := splitSymbol(pattern)
	if !wordLike(name) {
		return ""
	}
	return name
}

func splitSymbol(pattern string) (name string, declared, qualified bool) {
	text := strings.ReplaceAll(strings.TrimSpace(pattern), `\b`, "")
	for _, keyword := range []string{"func ", "type ", "class ", "def "} {
		if rest, found := strings.CutPrefix(text, keyword); found {
			text, declared = strings.TrimSpace(rest), true
			break
		}
	}
	text = strings.TrimSuffix(strings.TrimSuffix(text, `\(`), "(")
	if dot := strings.LastIndex(text, "."); dot >= 0 {
		text, qualified = text[dot+1:], true
	}
	return text, declared, qualified
}

func symbolStrength(pattern string) strength {
	text, declared, qualified := splitSymbol(pattern)
	if !wordLike(text) {
		return notSymbol
	}
	if declared || strings.Contains(text, "_") || humped(text) {
		return symbol
	}
	switch {
	case !titlecase(text):
		return notSymbol
	case qualified:
		return symbol
	default:
		return plainWord
	}
}

func wordLike(text string) bool {
	// No lowercase letter means SCREAMING_SNAKE: an env key is a literal no language server indexes.
	const minLength = 3
	return len(text) >= minLength && wordChars(text) && strings.ContainsFunc(text, unicode.IsLower)
}

func wordChars(text string) bool {
	for _, char := range text {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '_' {
			return false
		}
	}
	return true
}

func humped(text string) bool {
	var upperLater, lower bool
	for at, char := range text {
		lower = lower || unicode.IsLower(char)
		upperLater = upperLater || (at > 0 && unicode.IsUpper(char))
	}
	return upperLater && lower
}

func titlecase(text string) bool {
	for at, char := range text {
		if unicode.IsUpper(char) != (at == 0) {
			return false
		}
	}
	return true
}
