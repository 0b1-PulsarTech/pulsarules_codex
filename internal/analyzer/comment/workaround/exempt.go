package workaround

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func exemptRun(lines []bodyLine, reasons []string) bool {
	licence := wordmatch.New([]string{"copyright", "license", "licence"})
	var words []string
	for _, line := range lines {
		if strings.HasPrefix(line.text, lexer.SimplificationMarker) {
			return true
		}
		if _, found := licence.Find(line.text); found {
			return true
		}
		words = append(words, strings.Fields(strings.ToLower(line.text))...)
	}
	return givesReason(words, reasons)
}

func givesReason(words, reasons []string) bool {
	const minWords = 3
	for idx := range words {
		for _, reason := range reasons {
			opener := strings.Fields(strings.ToLower(reason))
			end := idx + len(opener)
			if len(opener) == 0 || end > len(words) ||
				!slices.EqualFunc(words[idx:end], opener, isSameWord) {
				continue
			}
			if countProse(words[end:]) >= minWords {
				return true
			}
		}
	}
	return false
}

func isSameWord(written, opener string) bool {
	return strings.Trim(written, "(,.;-") == opener
}

func countProse(words []string) int {
	count := 0
	for _, word := range words {
		hasDigit := strings.ContainsAny(word, "0123456789")
		if !hasDigit && strings.ContainsFunc(word, unicode.IsLetter) {
			count++
		}
	}
	return count
}

func withoutModifierUses(text, nextLine string) string {
	fields := strings.Fields(text)
	ahead := append(slices.Clone(fields), strings.Fields(nextLine)...)
	kept := make([]string, 0, len(fields))
	for idx, field := range fields {
		if isModifier(field, ahead[idx+1:]) {
			continue
		}
		kept = append(kept, field)
	}
	return strings.Join(kept, " ")
}

func isModifier(field string, following []string) bool {
	word := strings.Trim(field, "(\"',)")
	return strings.EqualFold(word, "temporary") && len(following) > 0 &&
		!isStopgapNoun(following[0])
}

func isStopgapNoun(word string) bool {
	return slices.Contains(
		[]string{
			"fix",
			"solution",
			"hack",
			"workaround",
			"measure",
			"patch",
			"stopgap",
			"until",
			"see",
		},
		strings.ToLower(strings.Trim(word, ".,;:!?")),
	)
}
