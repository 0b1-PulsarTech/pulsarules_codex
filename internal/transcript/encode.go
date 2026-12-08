package transcript

import "strings"

func Encode(path string) string {
	return strings.Map(func(char rune) rune {
		isWord := char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' ||
			char >= '0' && char <= '9'
		if isWord {
			return char
		}
		return '-'
	}, path)
}
