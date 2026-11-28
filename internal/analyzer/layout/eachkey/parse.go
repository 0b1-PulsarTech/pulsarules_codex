package eachkey

import "strings"

const blanks = " \t\r\n"

func check(body string) (string, bool) {
	// Only a block that names an item and has no usable key is reported.
	body = strings.TrimSpace(body)
	rest, found := strings.CutPrefix(body, "#each")
	if !found || rest == "" || !strings.ContainsAny(rest[:1], blanks) {
		return "", false
	}
	after, hasItem := afterAs(rest)
	if !hasItem {
		return "", false
	}
	open := topLevel(after, func(char byte) bool { return char == '(' })
	if open < 0 {
		return "each block has no key", true
	}
	key := strings.TrimSuffix(strings.TrimSpace(after[open+1:]), ")")
	names := topLevelSplit(after[:open], ',')
	if len(names) > 1 && strings.TrimSpace(key) == strings.TrimSpace(names[1]) {
		return "each block is keyed by its index", true
	}
	return "", false
}

func afterAs(rest string) (string, bool) {
	at := topLevel(rest, func(char byte) bool { return char == 'a' })
	for at >= 0 {
		end := at + 2
		if at > 0 && strings.ContainsAny(rest[at-1:at], blanks) &&
			strings.HasPrefix(rest[at:], "as") && end < len(rest) &&
			strings.ContainsAny(rest[end:end+1], blanks) {
			return rest[end:], true
		}
		next := topLevel(rest[at+1:], func(char byte) bool { return char == 'a' })
		if next < 0 {
			return "", false
		}
		at += 1 + next
	}
	return "", false
}

func topLevel(text string, match func(byte) bool) int {
	depth := 0
	for idx := 0; idx < len(text); idx++ {
		switch char := text[idx]; {
		case char == '\'' || char == '"' || char == '`':
			idx = quoteEnd(text, idx)
		case depth == 0 && match(char):
			return idx
		case strings.IndexByte("([{", char) >= 0:
			depth++
		case strings.IndexByte(")]}", char) >= 0:
			depth--
		}
	}
	return -1
}

func quoteEnd(text string, open int) int {
	for idx := open + 1; idx < len(text); idx++ {
		switch text[idx] {
		case '\\':
			idx++
		case text[open]:
			return idx
		}
	}
	return len(text)
}

func topLevelSplit(text string, sep byte) []string {
	var parts []string
	for {
		cut := topLevel(text, func(char byte) bool { return char == sep })
		if cut < 0 {
			return append(parts, text)
		}
		parts = append(parts, text[:cut])
		text = text[cut+1:]
	}
}
