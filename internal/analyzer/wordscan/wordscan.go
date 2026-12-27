package wordscan

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
		if !ascii.IsIdentStart(text[pos]) {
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

const tripleQuoteSize = 3

type measureScan struct {
	lang  language.ID
	text  string
	names []string
	size  int
}

func Measure(lang language.ID, text string) ([]string, int) {
	scan := measureScan{lang: lang, text: text}
	for pos := 0; pos < len(text); {
		switch {
		case isSpace(text[pos]):
			pos++
		case scan.literalAt(pos):
			pos = scan.readLiteral(pos)
			scan.size++
		case ascii.IsDigit(text[pos]):
			pos = skipNumber(text, pos)
			scan.size++
		case ascii.IsIdentStart(text[pos]):
			start := pos
			pos = wordEnd(text, pos)
			scan.size++
			if !isMember(text, start) {
				scan.names = append(scan.names, text[start:pos])
			}
		default:
			pos++
		}
	}
	return scan.names, scan.size
}

func skipNumber(text string, pos int) int {
	start := pos
	for pos < len(text) {
		char := text[pos]
		switch {
		case isNumberByte(char):
			pos++
		case char == '.' && pos+1 < len(text) && ascii.IsDigit(text[pos+1]):
			pos++
		case isExponentSign(text, start, pos):
			pos++
		default:
			return pos
		}
	}
	return pos
}

func isNumberByte(char byte) bool {
	return ascii.IsDigit(char) || ascii.IsLetter(char) || char == '_'
}

func isExponentSign(text string, start, pos int) bool {
	char := text[pos]
	if char != '+' && char != '-' {
		return false
	}
	hex := start+1 < len(text) && text[start] == '0' &&
		(text[start+1] == 'x' || text[start+1] == 'X')
	prev := text[pos-1]
	if hex {
		return prev == 'p' || prev == 'P'
	}
	return prev == 'e' || prev == 'E'
}

func readDartInterpolation(scan *measureScan, pos int) int {
	next := pos + 1
	if next < len(scan.text) && scan.text[next] == '{' {
		return scan.readExpression(next + 1)
	}
	if next < len(scan.text) && ascii.IsIdentStart(scan.text[next]) {
		end := wordEnd(scan.text, next)
		if cut := strings.IndexByte(scan.text[next:end], '$'); cut >= 0 {
			end = next + cut
		}
		if end > next {
			scan.names = append(scan.names, scan.text[next:end])
		}
		return end
	}
	return pos + 1
}

func isQuote(char byte) bool { return char == '\'' || char == '"' }

func isLineBreak(char byte) bool { return char == '\n' || char == '\r' }

func isSpace(char byte) bool {
	return char == ' ' || char == '\t' || char == '\n' || char == '\r' || char == '\f'
}

func isWordByte(char byte) bool {
	return ascii.IsIdentStart(char) || ascii.IsDigit(char)
}

func wordEnd(text string, pos int) int {
	for pos < len(text) && (ascii.IsIdentStart(text[pos]) || ascii.IsDigit(text[pos])) {
		pos++
	}
	return pos
}

func isMember(text string, start int) bool {
	idx := start - 1
	for idx >= 0 && isSpace(text[idx]) {
		idx--
	}
	if idx < 0 || text[idx] != '.' {
		return false
	}
	// Three dots are a spread, not a member access.
	return idx < 2 || text[idx-1] != '.' || text[idx-2] != '.'
}
