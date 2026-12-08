package correction

import (
	"cmp"
	"slices"
	"strings"
	"unicode"
)

type Kind string

const (
	KindAnalyzer Kind = "analyzer"
	KindRule     Kind = "rule"
	KindNew      Kind = "new"
)

type Known struct {
	ID   string
	Kind Kind
}

type Suggestion struct {
	Kind Kind   `json:"kind"`
	ID   string `json:"id"`
}

func (suggestion Suggestion) String() string {
	if suggestion.Kind == KindNew {
		return "new clause candidate"
	}
	return string(suggestion.Kind) + " " + suggestion.ID
}

func suggest(texts []string, known []Known) Suggestion {
	counts := make(map[Known]int, len(known))
	for _, text := range texts {
		mentioned := mentions(text)
		for _, candidate := range known {
			if slices.Contains(mentioned, candidate.ID) {
				counts[candidate]++
			}
		}
	}
	best, bestCount := Known{Kind: KindNew}, 0
	for candidate, count := range counts {
		if count > bestCount || count == bestCount && beats(candidate, best) {
			best, bestCount = candidate, count
		}
	}
	return Suggestion{Kind: best.Kind, ID: best.ID}
}

func beats(left, right Known) bool {
	if left.Kind != right.Kind {
		return left.Kind == KindAnalyzer
	}
	return cmp.Less(left.ID, right.ID)
}

func mentions(text string) []string {
	parts := strings.FieldsFunc(strings.ToLower(text), func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '-' && char != '_'
	})
	for index, part := range parts {
		parts[index] = strings.Trim(part, "-_")
	}
	return parts
}
