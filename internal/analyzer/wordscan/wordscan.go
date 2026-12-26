package wordscan

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
)

func Blank(text string, comments []syntax.Comment) string {
	buffer := []byte(text)
	for _, comment := range comments {
		if keptComment(comment) {
			continue
		}
		start := max(comment.Start, 0)
		end := min(comment.End, len(buffer))
		for idx := start; idx < end; idx++ {
			if buffer[idx] != '\n' && buffer[idx] != '\r' {
				buffer[idx] = ' '
			}
		}
	}
	return string(buffer)
}

func keptComment(comment syntax.Comment) bool {
	if comment.Directive {
		return true
	}
	// The lexer leaves linkname outside its directive list.
	return strings.HasPrefix(comment.Text, "//go:linkname ") ||
		strings.HasPrefix(comment.Text, "//export ")
}

func Words(text string) []string {
	var words []string
	for pos := 0; pos < len(text); {
		if !isWordStart(text[pos]) {
			pos++
			continue
		}
		start := pos
		pos++
		for pos < len(text) && isWordByte(text[pos]) {
			pos++
		}
		words = append(words, text[start:pos])
	}
	return words
}

func Measure(text string) ([]string, int) {
	var names []string
	size := 0
	for pos := 0; pos < len(text); {
		switch {
		case isSpace(text[pos]):
			pos++
		case text[pos] == '"' || text[pos] == '\'' || text[pos] == '`':
			pos = skipLiteral(text, pos)
			size++
		case ascii.IsDigit(text[pos]):
			pos = skipNumber(text, pos)
			size++
		case isWordStart(text[pos]):
			start := pos
			pos++
			for pos < len(text) && isWordByte(text[pos]) {
				pos++
			}
			size++
			if start == 0 || text[start-1] != '.' {
				names = append(names, text[start:pos])
			}
		default:
			pos++
		}
	}
	return names, size
}

func skipLiteral(text string, pos int) int {
	quote := text[pos]
	for pos++; pos < len(text); pos++ {
		if text[pos] == '\\' {
			pos++
			continue
		}
		if text[pos] == quote {
			return pos + 1
		}
	}
	return len(text)
}

func skipNumber(text string, pos int) int {
	for pos < len(text) {
		char := text[pos]
		if ascii.IsDigit(char) || char == '_' {
			pos++
			continue
		}
		if char == '.' && pos+1 < len(text) && ascii.IsDigit(text[pos+1]) {
			pos++
			continue
		}
		return pos
	}
	return pos
}

func isSpace(char byte) bool {
	return char == ' ' || char == '\t' || char == '\n' || char == '\r' || char == '\f'
}

func isWordStart(char byte) bool {
	return char == '_' || char == '$' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func isWordByte(char byte) bool {
	return isWordStart(char) || ascii.IsDigit(char)
}
