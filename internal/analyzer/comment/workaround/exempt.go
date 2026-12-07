package workaround

import (
	"slices"
	"strings"
	"unicode"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordmatch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func exemptRun(lines []bodyLine) bool {
	licence := wordmatch.New([]string{"copyright", "license", "licence"})
	for _, line := range lines {
		if strings.HasPrefix(line.text, lexer.SimplificationMarker) || hasTrackerID(line.text) {
			return true
		}
		if _, found := licence.Find(line.text); found {
			return true
		}
	}
	return false
}

func hasTrackerID(text string) bool {
	isSeparator := func(char rune) bool {
		return !unicode.IsLetter(char) && !unicode.IsDigit(char) && char != '-' && char != '#'
	}
	for token := range strings.FieldsFuncSeq(text, isSeparator) {
		if isIssueNumber(token) || isProjectKey(token) {
			return true
		}
	}
	return false
}

func isIssueNumber(token string) bool {
	digits, found := strings.CutPrefix(token, "#")
	return found && digits != "" && strings.Trim(digits, "0123456789") == ""
}

func isProjectKey(token string) bool {
	key, number, found := strings.Cut(token, "-")
	if !found || len(key) < 2 || number == "" {
		return false
	}
	return strings.IndexFunc(key, func(char rune) bool { return !unicode.IsUpper(char) }) < 0 &&
		strings.Trim(number, "0123456789") == ""
}

func withoutCodeSpans(text string) string {
	var kept strings.Builder
	inSpan := false
	for _, char := range text {
		if char == '`' {
			inSpan = !inSpan
			continue
		}
		if !inSpan {
			kept.WriteRune(char)
		}
	}
	return kept.String()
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
		[]string{"fix", "solution", "hack", "workaround", "measure", "patch", "stopgap", "until"},
		strings.ToLower(strings.Trim(word, ".,;:!?")),
	)
}
