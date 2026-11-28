package wordmatch

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

type Matcher struct {
	terms []string
}

func New(terms []string) Matcher {
	kept := make([]string, 0, len(terms))
	for _, term := range terms {
		if lowered := strings.ToLower(strings.TrimSpace(term)); lowered != "" {
			kept = append(kept, lowered)
		}
	}
	return Matcher{terms: kept}
}

func (matcher Matcher) Empty() bool {
	return len(matcher.terms) == 0
}

func (matcher Matcher) Find(text string) (string, bool) {
	lowered := strings.ToLower(text)
	for _, term := range matcher.terms {
		if hasWord(lowered, term) {
			return term, true
		}
	}
	return "", false
}

func hasWord(text, term string) bool {
	for from := 0; from < len(text); {
		at := strings.Index(text[from:], term)
		if at < 0 {
			return false
		}
		start := from + at
		end := start + len(term)
		if boundaryBefore(text, start) && boundaryAfter(text, end) {
			return true
		}
		from = start + 1
	}
	return false
}

func boundaryBefore(text string, at int) bool {
	if at == 0 {
		return true
	}
	last, _ := utf8.DecodeLastRuneInString(text[:at])
	return !isWordRune(last)
}

func boundaryAfter(text string, at int) bool {
	if at >= len(text) {
		return true
	}
	next, _ := utf8.DecodeRuneInString(text[at:])
	return !isWordRune(next)
}

func isWordRune(char rune) bool {
	return char == '_' || unicode.IsLetter(char) || unicode.IsDigit(char)
}
