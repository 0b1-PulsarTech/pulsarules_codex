package editintent

import "strings"

func Apply(before, old, replacement string) (string, bool) {
	if old == "" || strings.Count(before, old) != 1 {
		return before, false
	}
	return strings.Replace(before, old, replacement, 1), true
}

func ApplyAll(before, old, replacement string) (string, bool) {
	if old == "" || !strings.Contains(before, old) {
		return before, false
	}
	return strings.ReplaceAll(before, old, replacement), true
}
