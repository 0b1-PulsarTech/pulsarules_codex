package cssdecl

import "strings"

type Declaration struct {
	Property, Value string
	Start           int
}

func Declarations(text string) []Declaration {
	scan := &scanner{text: text}
	scan.run()
	return scan.out
}

type scanner struct {
	text   string
	out    []Declaration
	buf    strings.Builder
	start  int
	parens int
	quote  byte
}

func (scan *scanner) run() {
	scan.start = -1
	idx := 0
	for idx < len(scan.text) {
		idx = scan.step(idx)
	}
	scan.finish()
}

func (scan *scanner) step(idx int) int {
	if scan.quote != 0 {
		return scan.quotedStep(idx)
	}
	char := scan.text[idx]
	if char == '/' {
		if next := scan.commentEnd(idx); next >= 0 {
			return next
		}
	}
	if char == '"' || char == '\'' {
		scan.quote = char
		scan.add(char, idx)
		return idx + 1
	}
	if char == '(' || char == ')' {
		return scan.parenStep(char, idx)
	}
	if scan.parens == 0 {
		switch char {
		case ';', '}':
			scan.finish()
			return idx + 1
		case '{':
			scan.reset()
			return idx + 1
		}
	}
	scan.add(char, idx)
	return idx + 1
}

func (scan *scanner) quotedStep(idx int) int {
	char := scan.text[idx]
	scan.add(char, idx)
	if char == '\\' && idx+1 < len(scan.text) {
		scan.add(scan.text[idx+1], idx+1)
		return idx + 2
	}
	if char == scan.quote {
		scan.quote = 0
	}
	return idx + 1
}

func (scan *scanner) commentEnd(idx int) int {
	if idx+1 >= len(scan.text) {
		return -1
	}
	switch scan.text[idx+1] {
	case '*':
		end := strings.Index(scan.text[idx+2:], "*/")
		if end < 0 {
			return len(scan.text)
		}
		return idx + 2 + end + 2
	case '/':
		if scan.parens != 0 {
			return -1
		}
		end := strings.IndexByte(scan.text[idx+2:], '\n')
		if end < 0 {
			return len(scan.text)
		}
		return idx + 2 + end
	}
	return -1
}

func (scan *scanner) parenStep(char byte, idx int) int {
	if char == '(' {
		scan.parens++
	} else if scan.parens > 0 {
		scan.parens--
	}
	scan.add(char, idx)
	return idx + 1
}

func (scan *scanner) add(char byte, offset int) {
	if scan.start < 0 && !isSpace(char) {
		scan.start = offset
	}
	scan.buf.WriteByte(char)
}

func (scan *scanner) reset() {
	scan.buf.Reset()
	scan.start = -1
}

func (scan *scanner) finish() {
	if scan.start >= 0 {
		segment := scan.buf.String()
		if colon := strings.IndexByte(segment, ':'); colon > 0 {
			property := strings.TrimSpace(segment[:colon])
			value := strings.TrimSpace(segment[colon+1:])
			if property != "" && value != "" {
				scan.out = append(scan.out, Declaration{
					Property: property, Value: value, Start: scan.start,
				})
			}
		}
	}
	scan.reset()
}

func isSpace(char byte) bool {
	return char == ' ' || char == '\t' || char == '\r' || char == '\n'
}
