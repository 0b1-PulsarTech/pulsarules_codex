package effectassign

import "strings"

func forbidden() []string { return []string{"//", "/*", "=>", "'", "\"", "`"} }

func keywords() []string {
	return []string{"function", "await", "new", "yield", "class", "return", "delete"}
}

func operators() []string { return []string{"??=", "||=", "&&=", "="} }

func onlyAssignments(body string) bool {
	if strings.TrimSpace(body) == "" || hasCall(body) || hasAny(body, forbidden()) {
		return false
	}
	for _, keyword := range keywords() {
		if hasWord(body, keyword) {
			return false
		}
	}
	return derivesEach(body)
}

func derivesEach(body string) bool {
	statements := 0
	for statement := range strings.FieldsFuncSeq(body, func(char rune) bool {
		return char == ';' || char == '\n'
	}) {
		statement = strings.TrimSpace(statement)
		if statement == "" {
			continue
		}
		statements++
		if value, assigned := assignedValue(statement); !assigned || !readsState(value) {
			return false
		}
	}
	return statements > 0
}

func assignedValue(statement string) (string, bool) {
	rest, named := afterName(statement)
	if !named {
		return "", false
	}
	for _, operator := range operators() {
		value, found := strings.CutPrefix(rest, operator)
		if found && !strings.HasPrefix(value, "=") && strings.TrimSpace(value) != "" {
			return value, true
		}
	}
	return "", false
}

func afterName(statement string) (string, bool) {
	end := 0
	for end < len(statement) && isWord(statement[end]) {
		end++
	}
	if end == 0 || statement[0] >= '0' && statement[0] <= '9' {
		return "", false
	}
	return strings.TrimLeft(statement[end:], blanks), true
}

func hasCall(body string) bool {
	for idx := 1; idx < len(body); idx++ {
		if body[idx] != '(' {
			continue
		}
		before := strings.TrimRight(body[:idx], blanks)
		if before != "" &&
			(isWord(before[len(before)-1]) || strings.ContainsRune(")]>?", rune(before[len(before)-1]))) {
			return true
		}
	}
	return false
}

func hasAny(body string, needles []string) bool {
	for _, needle := range needles {
		if strings.Contains(body, needle) {
			return true
		}
	}
	return false
}

func hasWord(body, word string) bool {
	for from := 0; ; {
		rel := strings.Index(body[from:], word)
		if rel < 0 {
			return false
		}
		start, end := from+rel, from+rel+len(word)
		if (start == 0 || !isWord(body[start-1])) && (end == len(body) || !isWord(body[end])) {
			return true
		}
		from = end
	}
}
