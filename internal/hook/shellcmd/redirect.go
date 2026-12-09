package shellcmd

import "strings"

type Redirect struct {
	// Op is the operator with its file descriptor: ">", ">>", "2>", "&>", "2>&", "<".
	Op     string
	Target string
}

func (redirect Redirect) Writes() bool {
	return strings.Contains(redirect.Op, ">") && !strings.HasSuffix(redirect.Op, "&")
}

func (scan *scanner) redirect(runes []rune, idx int, prefix string) int {
	start := idx
	operator := prefix
	if operator == "" {
		operator = scan.descriptor()
	}
	operator += string(runes[idx])
	for idx+1 < len(runes) && continuesOperator(operator, runes[idx+1]) {
		idx++
		operator += string(runes[idx])
	}
	scan.operator = operator
	return idx - start
}

func continuesOperator(operator string, next rune) bool {
	switch {
	case strings.HasSuffix(operator, "<<<") || strings.HasSuffix(operator, "&") ||
		strings.HasSuffix(operator, "|"):
		return false
	case strings.HasSuffix(operator, "<<"):
		return next == '<'
	case strings.HasSuffix(operator, "<"):
		return next == '<' || next == '>' || next == '&'
	case strings.HasSuffix(operator, ">>"):
		return next == '&'
	default:
		return next == '>' || next == '&' || next == '|'
	}
}

func (scan *scanner) descriptor() string {
	word := scan.word.String()
	isDescriptor := scan.started && !scan.quoted && word != "" &&
		strings.Trim(word, "0123456789") == ""
	if !isDescriptor {
		scan.endWord()
		return ""
	}
	scan.word.Reset()
	scan.started = false
	return word
}
