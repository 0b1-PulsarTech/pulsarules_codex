package wordscan

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ascii"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type literalSpec struct {
	close     string
	escape    bool
	multiline bool
	mode      quoteMode
}

type quoteMode uint8

const (
	modeDart quoteMode = iota + 1
	modeScript
	modePython
)

func (scan *measureScan) literalAt(pos int) bool {
	char := scan.text[pos]
	if isQuote(char) {
		return true
	}
	switch scan.lang {
	case language.Dart:
		return char == 'r' && pos+1 < len(scan.text) && isQuote(scan.text[pos+1])
	case language.Python:
		return scan.pythonPrefixLen(pos) > 0
	default:
		return char == '`'
	}
}

func (scan *measureScan) readLiteral(pos int) int {
	switch scan.lang {
	case language.Dart:
		return scan.readDartLiteral(pos)
	case language.Python:
		return scan.readPythonLiteral(pos)
	}
	quote := scan.text[pos]
	if quote == '`' {
		spec := literalSpec{close: "`", multiline: true}
		if scan.lang != language.Go {
			spec.escape = true
			spec.mode = modeScript
		}
		return scan.scanQuoted(pos+1, spec)
	}
	return scan.scanQuoted(pos+1, literalSpec{close: string(quote), escape: true})
}

func (scan *measureScan) readDartLiteral(pos int) int {
	raw := scan.text[pos] == 'r'
	if raw {
		pos++
	}
	closeText, start := scan.quoteOpen(pos)
	spec := literalSpec{
		close: closeText, multiline: len(closeText) == tripleQuoteSize, escape: !raw,
	}
	if !raw {
		spec.mode = modeDart
	}
	return scan.scanQuoted(start, spec)
}

func (scan *measureScan) readPythonLiteral(pos int) int {
	prefixLen := scan.pythonPrefixLen(pos)
	prefix := scan.text[pos : pos+prefixLen]
	closeText, start := scan.quoteOpen(pos + prefixLen)
	spec := literalSpec{
		close: closeText, escape: true, multiline: len(closeText) == tripleQuoteSize,
	}
	if strings.ContainsAny(prefix, "fFtT") {
		spec.mode = modePython
	}
	return scan.scanQuoted(start, spec)
}

func (scan *measureScan) quoteOpen(pos int) (string, int) {
	quote := scan.text[pos]
	if pos+2 < len(scan.text) && scan.text[pos+1] == quote && scan.text[pos+2] == quote {
		return strings.Repeat(string(quote), tripleQuoteSize), pos + tripleQuoteSize
	}
	return string(quote), pos + 1
}

func (scan *measureScan) pythonPrefixLen(pos int) int {
	if !isPythonPrefixLetter(scan.text[pos]) {
		return 0
	}
	if pos+2 < len(scan.text) && isPythonPrefixLetter(scan.text[pos+1]) &&
		isQuote(scan.text[pos+2]) {
		return 2
	}
	if pos+1 < len(scan.text) && isQuote(scan.text[pos+1]) {
		return 1
	}
	return 0
}

func isPythonPrefixLetter(char byte) bool {
	return strings.IndexByte("rRbBfFuUtT", char) >= 0
}

func (scan *measureScan) scanQuoted(pos int, spec literalSpec) int {
	for pos < len(scan.text) {
		char := scan.text[pos]
		if spec.escape && char == '\\' {
			pos = min(pos+2, len(scan.text))
			continue
		}
		if !spec.multiline && isLineBreak(char) {
			return pos
		}
		if strings.HasPrefix(scan.text[pos:], spec.close) {
			return pos + len(spec.close)
		}
		switch {
		case spec.mode == modeDart && char == '$':
			pos = readDartInterpolation(scan, pos)
		case spec.mode == modeScript && scan.templateStart(pos):
			pos = scan.readExpression(pos + 2)
		case spec.mode == modePython && char == '{':
			pos = scan.scanPythonBrace(pos)
		default:
			pos++
		}
	}
	return len(scan.text)
}

func (scan *measureScan) templateStart(pos int) bool {
	return scan.text[pos] == '$' && pos+1 < len(scan.text) && scan.text[pos+1] == '{'
}

func (scan *measureScan) scanPythonBrace(pos int) int {
	if pos+1 < len(scan.text) && scan.text[pos+1] == '{' {
		return pos + 2
	}
	return scan.readExpression(pos + 1)
}

func (scan *measureScan) readExpression(pos int) int {
	depth := 1
	for pos < len(scan.text) {
		char := scan.text[pos]
		switch {
		case char == '{':
			depth++
			pos++
		case char == '}':
			depth--
			pos++
			if depth == 0 {
				return pos
			}
		case scan.literalAt(pos):
			pos = scan.readLiteral(pos)
		case ascii.IsDigit(char):
			pos = skipNumber(scan.text, pos)
		case ascii.IsIdentStart(char):
			start := pos
			pos = wordEnd(scan.text, pos)
			if !isMember(scan.text, start) {
				scan.names = append(scan.names, scan.text[start:pos])
			}
		default:
			pos++
		}
	}
	return pos
}
