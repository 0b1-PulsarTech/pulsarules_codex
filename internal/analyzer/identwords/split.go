package identwords

import (
	"strings"
	"unicode"
)

type boundaryFunc func(runes []rune, idx int) bool

func Split(name string) []string {
	return split(name, isBoundary)
}

func SplitLiteralLower(name string) []string {
	words := split(name, isLiteralBoundary)
	for idx, word := range words {
		words[idx] = strings.ToLower(word)
	}
	return words
}

func split(name string, isBreak boundaryFunc) []string {
	runes := []rune(name)
	var words []string
	start := -1
	for idx, char := range runes {
		if !isWordRune(char) {
			words, start = appendWord(words, runes, start, idx), -1
			continue
		}
		if start >= 0 && isBreak(runes, idx) {
			words, start = appendWord(words, runes, start, idx), -1
		}
		if start < 0 {
			start = idx
		}
	}
	return appendWord(words, runes, start, len(runes))
}

func isWordRune(char rune) bool {
	return unicode.IsLetter(char) || unicode.IsDigit(char) || unicode.Is(unicode.Mn, char)
}

func appendWord(words []string, runes []rune, start, end int) []string {
	if start < 0 {
		return words
	}
	return append(words, string(runes[start:end]))
}

func isBoundary(runes []rune, idx int) bool {
	return isLiteralBoundary(runes, idx) && !isPluralStart(runes, idx)
}

func isLiteralBoundary(runes []rune, idx int) bool {
	if !unicode.IsUpper(runes[idx]) {
		return false
	}
	back := idx - 1
	for back > 0 && unicode.Is(unicode.Mn, runes[back]) {
		back--
	}
	prev := runes[back]
	if unicode.IsLower(prev) || unicode.IsDigit(prev) {
		return true
	}
	return unicode.IsUpper(prev) && idx+1 < len(runes) && unicode.IsLower(runes[idx+1])
}

func isPluralStart(runes []rune, idx int) bool {
	back := idx - 1
	for back > 0 && unicode.Is(unicode.Mn, runes[back]) {
		back--
	}
	if !unicode.IsUpper(runes[back]) || idx+1 >= len(runes) {
		return false
	}
	return isPluralEnd(runes, idx+1)
}

func isPluralEnd(runes []rune, idx int) bool {
	if runes[idx] != 's' {
		return false
	}
	return idx+1 >= len(runes) || !unicode.IsLower(runes[idx+1])
}
