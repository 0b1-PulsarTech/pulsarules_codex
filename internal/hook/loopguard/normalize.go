package loopguard

import (
	"strings"
	"unicode/utf8"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

type Failure struct {
	Tool  string
	Input string
	Error string
}

func (fail Failure) Fingerprint() string {
	return eventlog.Key(
		fail.Tool + "\x00" + spaced(fail.Input) + "\x00" + normalizeError(fail.Error),
	)
}

func (fail Failure) Label() string {
	const labelBytes = 80
	input := spaced(fail.Input)
	if input == "" {
		return fail.Tool
	}
	if len(input) > labelBytes {
		cut := labelBytes
		for cut > 0 && !utf8.RuneStart(input[cut]) {
			cut--
		}
		input = input[:cut] + "..."
	}
	return fail.Tool + ": " + input
}

func spaced(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

func normalizeError(text string) string {
	runes := []rune(stripEscapes(text))
	var out strings.Builder
	for idx := 0; idx < len(runes); {
		if !isDigit(runes[idx]) {
			out.WriteRune(runes[idx])
			idx++
			continue
		}
		end := numberEnd(runes, idx)
		if isVolatile(runes, idx, end) {
			out.WriteRune('#')
		} else {
			out.WriteString(string(runes[idx:end]))
		}
		idx = end
	}
	return spaced(out.String())
}

func numberEnd(runes []rune, start int) int {
	end := start
	for end < len(runes) && isDigit(runes[end]) {
		end++
	}
	if end+1 < len(runes) && runes[end] == '.' && isDigit(runes[end+1]) {
		for end++; end < len(runes) && isDigit(runes[end]); end++ {
		}
	}
	return end
}

func isVolatile(runes []rune, start, end int) bool {
	const idDigits, unitSpan = 4, 3
	// A short bare number is part of what the failure says; only ids, times and durations drift.
	if end-start >= idDigits {
		return true
	}
	if start > 0 && runes[start-1] == ':' || end < len(runes) && runes[end] == ':' {
		return true
	}
	rest := string(runes[end:min(len(runes), end+unitSpan)])
	for _, unit := range []string{"ms", "us", "ns", "s", "m", "h"} {
		if strings.HasPrefix(rest, unit) && !startsWord(rest[len(unit):]) {
			return true
		}
	}
	return false
}

func startsWord(text string) bool {
	return text != "" && (isLetter(text[0]) || text[0] >= '0' && text[0] <= '9')
}

func isDigit(char rune) bool { return char >= '0' && char <= '9' }

func stripEscapes(text string) string {
	const escape = 0x1b
	var out strings.Builder
	for idx := 0; idx < len(text); idx++ {
		if text[idx] != escape {
			out.WriteByte(text[idx])
			continue
		}
		// A colour or cursor sequence ends at its first letter.
		for idx++; idx < len(text) && !isLetter(text[idx]); idx++ {
		}
	}
	return out.String()
}

func isLetter(char byte) bool {
	return (char >= 'a' && char <= 'z') || (char >= 'A' && char <= 'Z')
}
