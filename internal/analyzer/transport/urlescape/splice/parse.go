package splice

import "strings"

type Part struct {
	Text string
	Expr bool
	Safe bool
}

type Dialect struct {
	Quotes    string
	Templated string
	FString   bool
	Open      string
	Bare      bool
}

func Parse(text string, dialect Dialect) []Part {
	operands := splitTop(text, dialect)
	parts := make([]Part, 0, len(operands))
	for _, operand := range operands {
		parts = append(parts, operandParts(strings.TrimSpace(operand), dialect)...)
	}
	return parts
}

func splitTop(text string, dialect Dialect) []string {
	var operands []string
	depth, start := 0, 0
	for idx := 0; idx < len(text); idx++ {
		switch char := text[idx]; {
		case strings.IndexByte(dialect.Quotes, char) >= 0:
			idx = stringEnd(text, idx, dialect) - 1
		case strings.IndexByte("([{", char) >= 0:
			depth++
		case strings.IndexByte(")]}", char) >= 0:
			depth--
		case char == '+' && depth == 0:
			operands = append(operands, text[start:idx])
			start = idx + 1
		}
	}
	return append(operands, text[start:])
}

func operandParts(operand string, dialect Dialect) []Part {
	quote := 0
	for quote < len(operand) && isLetter(operand[quote]) {
		quote++
	}
	if quote >= len(operand) || strings.IndexByte(dialect.Quotes, operand[quote]) < 0 ||
		stringEnd(operand, quote, dialect) != len(operand) {
		return []Part{{Text: operand, Expr: true}}
	}
	body := operand[quote+1 : len(operand)-1]
	fstring := dialect.FString && strings.ContainsAny(operand[:quote], "fF")
	if fstring || strings.IndexByte(dialect.Templated, operand[quote]) >= 0 {
		return bodyParts(body, dialect, fstring)
	}
	return []Part{{Text: body}}
}

func bodyParts(body string, dialect Dialect, fstring bool) []Part {
	var parts []Part
	var literal strings.Builder
	for idx := 0; idx < len(body); {
		rest := body[idx:]
		if char, width, ok := escaped(rest, fstring); ok {
			literal.WriteByte(char)
			idx += width
			continue
		}
		if part, width, ok := interpolation(rest, dialect, fstring); ok {
			parts = appendLiteral(parts, &literal)
			parts = append(parts, part)
			idx += width
			continue
		}
		literal.WriteByte(rest[0])
		idx++
	}
	return appendLiteral(parts, &literal)
}

func appendLiteral(parts []Part, literal *strings.Builder) []Part {
	if literal.Len() == 0 {
		return parts
	}
	parts = append(parts, Part{Text: literal.String()})
	literal.Reset()
	return parts
}

func escaped(rest string, fstring bool) (char byte, width int, ok bool) {
	if rest[0] == '\\' && len(rest) > 1 {
		return rest[1], 2, true
	}
	if fstring && (strings.HasPrefix(rest, "{{") || strings.HasPrefix(rest, "}}")) {
		return rest[0], 2, true
	}
	return 0, 0, false
}

func interpolation(rest string, dialect Dialect, fstring bool) (part Part, width int, ok bool) {
	if dialect.Open != "" && strings.HasPrefix(rest, dialect.Open) {
		if end := closeIndex(rest, len(dialect.Open), dialect); end >= 0 {
			inner := fieldExpr(rest[len(dialect.Open):end], fstring)
			return Part{Text: inner, Expr: true}, end + 1, true
		}
	}
	if dialect.Bare && rest[0] == '$' && len(rest) > 1 && isIdentStart(rest[1]) {
		name := identRun(rest[1:])
		return Part{Text: name, Expr: true}, 1 + len(name), true
	}
	return Part{}, 0, false
}

func stringEnd(text string, start int, dialect Dialect) int {
	quote := text[start]
	templated := strings.IndexByte(dialect.Templated, quote) >= 0 && dialect.Open != ""
	for idx := start + 1; idx < len(text); idx++ {
		switch {
		case text[idx] == '\\':
			idx++
		case text[idx] == quote:
			return idx + 1
		case templated && strings.HasPrefix(text[idx:], dialect.Open):
			end := closeIndex(text, idx+len(dialect.Open), dialect)
			if end < 0 {
				return len(text)
			}
			idx = end
		}
	}
	return len(text)
}

func closeIndex(text string, from int, dialect Dialect) int {
	depth := 1
	for idx := from; idx < len(text); idx++ {
		switch char := text[idx]; {
		case strings.IndexByte(dialect.Quotes, char) >= 0:
			idx = stringEnd(text, idx, dialect) - 1
		case char == '{':
			depth++
		case char == '}':
			depth--
			if depth == 0 {
				return idx
			}
		}
	}
	return -1
}

func fieldExpr(inner string, fstring bool) string {
	if fstring {
		if cut := strings.IndexAny(inner, "!:"); cut >= 0 {
			inner = inner[:cut]
		}
	}
	return strings.TrimSpace(inner)
}

func identRun(text string) string {
	end := 0
	for end < len(text) && (isIdentStart(text[end]) || text[end] >= '0' && text[end] <= '9') {
		end++
	}
	return text[:end]
}

func isLetter(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func isIdentStart(char byte) bool { return isLetter(char) || char == '_' }
