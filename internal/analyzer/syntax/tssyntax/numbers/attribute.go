package numbers

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
)

func InAttribute(text string, firstLine int) []syntax.Number {
	var found []syntax.Number
	for pos := 0; pos < len(text); {
		if !ascii.IsDigit(text[pos]) || !startsNumber(text, pos) {
			pos++
			continue
		}
		end := numberEnd(text, pos)
		if endsNumber(text[end:]) {
			found = append(found, syntax.Number{
				Value: text[pos:end],
				Line:  firstLine + strings.Count(text[:pos], "\n"),
			})
		}
		pos = end
	}
	return found
}

func startsNumber(text string, pos int) bool {
	if pos > 0 && (isWord(text[pos-1]) || text[pos-1] == '.') {
		return false
	}
	return pos < 2 || text[pos-1] != '-' || !isWord(text[pos-2])
}

func numberEnd(text string, pos int) int {
	end := pos
	for end < len(text) && (ascii.IsDigit(text[end]) || text[end] == '_') {
		end++
	}
	fraction := end + 1
	if end < len(text) && text[end] == '.' && fraction < len(text) &&
		ascii.IsDigit(text[fraction]) {
		end = fraction
		for end < len(text) && ascii.IsDigit(text[end]) {
			end++
		}
	}
	return end
}

func endsNumber(rest string) bool {
	if rest == "" || !isWord(rest[0]) {
		return true
	}
	units := []string{"em", "rem", "px", "ch", "ex", "lh", "vh", "vw", "fr", "ms", "s", "deg"}
	for _, unit := range units {
		after, found := strings.CutPrefix(rest, unit)
		if found && (after == "" || !isWord(after[0])) {
			return true
		}
	}
	return false
}

func isWord(char byte) bool {
	return ascii.IsDigit(char) || char == '_' || char == '$' ||
		('a' <= char && char <= 'z') || ('A' <= char && char <= 'Z')
}
