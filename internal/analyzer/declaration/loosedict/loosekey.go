package loosedict

import (
	"slices"
	"strings"
)

func (shape shape) firstLooseText(texts []string) string {
	idx := slices.IndexFunc(texts, shape.isLoose)
	// The key pass runs second, so it never renames a finding the first pass gives.
	if idx < 0 && shape.anyKey {
		idx = slices.IndexFunc(texts, hasLooseValue)
	}
	if idx < 0 {
		return ""
	}
	return texts[idx]
}

func hasLooseValue(text string) bool {
	for {
		_, tail, isFound := strings.Cut(text, "map[")
		if !isFound {
			return false
		}
		value := tail[keyEnd(tail):]
		if leadingWord(value) == "any" || strings.HasPrefix(value, "interface{}") {
			return true
		}
		text = tail
	}
}

func keyEnd(tail string) int {
	depth := 1
	for idx, char := range tail {
		switch char {
		case '[':
			depth++
		case ']':
			depth--
		}
		if depth == 0 {
			return idx + 1
		}
	}
	return len(tail)
}
