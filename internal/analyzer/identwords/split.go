package identwords

import "unicode"

func Split(name string) []string {
	runes := []rune(name)
	var words []string
	start := -1
	for idx, char := range runes {
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			words, start = appendWord(words, runes, start, idx), -1
			continue
		}
		if start >= 0 && isBoundary(runes, idx) {
			words, start = appendWord(words, runes, start, idx), -1
		}
		if start < 0 {
			start = idx
		}
	}
	return appendWord(words, runes, start, len(runes))
}

func appendWord(words []string, runes []rune, start, end int) []string {
	if start < 0 {
		return words
	}
	return append(words, string(runes[start:end]))
}

func isBoundary(runes []rune, idx int) bool {
	prev, cur := runes[idx-1], runes[idx]
	if !unicode.IsUpper(cur) {
		return false
	}
	if unicode.IsLower(prev) || unicode.IsDigit(prev) {
		return true
	}
	if !unicode.IsUpper(prev) || idx+1 >= len(runes) || !unicode.IsLower(runes[idx+1]) {
		return false
	}
	return !isPluralEnd(runes, idx+1)
}

func isPluralEnd(runes []rune, idx int) bool {
	if runes[idx] != 's' {
		return false
	}
	return idx+1 >= len(runes) || !unicode.IsLower(runes[idx+1])
}
