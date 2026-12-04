package editintent

import "strings"

func tsFunc(after string) (sig, body, check string) {
	after = tsSkipGenerics(after)
	open := strings.IndexByte(after, '(')
	if open < 0 {
		return "", "", ""
	}
	closeAt := matchClose(after, open)
	if closeAt < 0 {
		return "", "", ""
	}
	params := strings.Join(strings.Fields(after[open+1:closeAt]), " ")
	params = strings.TrimSuffix(params, ",")
	rest := after[closeAt+1:]
	header, tail := rest, ""
	if brace := strings.IndexAny(rest, "{;"); brace >= 0 {
		header, tail = rest[:brace], rest[brace:]
	}
	ret := strings.Join(strings.Fields(header), " ")
	check = tsCheck(params, ret)
	if strings.HasPrefix(tail, ";") {
		return "(" + params + ")" + ret, "", check
	}
	return "(" + params + ")" + ret, tsBody(tail), check
}

func matchClose(text string, open int) int {
	depth := 0
	for pos := open; pos < len(text); pos++ {
		switch text[pos] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 {
				return pos
			}
		}
	}
	return -1
}

func tsBody(text string) string {
	depth := 0
	for pos := 0; pos < len(text); pos++ {
		switch text[pos] {
		case '(', '[', '{':
			depth++
		case ')', ']', '}':
			depth--
			if depth == 0 && text[pos] == '}' {
				return strings.Join(strings.Fields(text[:pos+1]), " ")
			}
		case ';', '\n':
			if depth == 0 && strings.TrimSpace(text[:pos]) != "" {
				return strings.Join(strings.Fields(text[:pos]), " ")
			}
		}
	}
	return strings.Join(strings.Fields(text), " ")
}
