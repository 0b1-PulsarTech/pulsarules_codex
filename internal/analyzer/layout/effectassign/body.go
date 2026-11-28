package effectassign

import "strings"

const (
	effect = "$effect"
	blanks = " \t\r\n"
)

func assignOnly(script string) ([]int, int) {
	// Every doubtful shape (call, comment, keyword, member target) is skipped on purpose.
	text, steps := blank(script)
	pairs, pairSteps := pairBraces(text)
	steps += pairSteps
	var found []int
	for from := 0; ; {
		rel := strings.Index(text[from:], effect)
		if rel < 0 {
			return found, steps
		}
		at := from + rel
		from = at + len(effect)
		steps++
		body, ok := effectBody(text, at, pairs)
		if ok {
			steps += len(body)
		}
		if ok && onlyAssignments(body) {
			found = append(found, at)
		}
	}
}

func effectBody(text string, at int, pairs []int) (string, bool) {
	if at > 0 && isWord(text[at-1]) {
		return "", false
	}
	pos := at + len(effect)
	for _, token := range []string{"(", "(", ")", "=>", "{"} {
		pos += len(text[pos:]) - len(strings.TrimLeft(text[pos:], blanks))
		if !strings.HasPrefix(text[pos:], token) {
			return "", false
		}
		pos += len(token)
	}
	if end := pairs[pos-1]; end >= 0 {
		return text[pos:end], true
	}
	return "", false
}

func pairBraces(text string) ([]int, int) {
	pairs := make([]int, len(text))
	var open []int
	for idx := range len(text) {
		pairs[idx] = -1
		switch text[idx] {
		case '{':
			open = append(open, idx)
		case '}':
			if len(open) > 0 {
				pairs[open[len(open)-1]] = idx
				open = open[:len(open)-1]
			}
		}
	}
	return pairs, len(text)
}

func isWord(char byte) bool {
	return char == '_' || char == '$' || char >= '0' && char <= '9' ||
		char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}
