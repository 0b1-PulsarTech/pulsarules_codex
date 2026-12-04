package version

import (
	"bytes"
	"iter"
	"strings"
)

func pinsPatch(constraint string) bool {
	for range patches(constraint) {
		return true
	}
	return false
}

func pinsNonZeroPatch(constraint string) bool {
	for patch := range patches(constraint) {
		if patch != "0" {
			return true
		}
	}
	return false
}

func patches(constraint string) iter.Seq[string] {
	const versionParts = 3
	separated := func(char rune) bool { return char == ' ' || char == ',' || char == '|' }
	return func(yield func(string) bool) {
		for token := range strings.FieldsFuncSeq(constraint, separated) {
			parts := strings.Split(strings.TrimLeft(token, "<>=!~^v"), ".")
			if len(parts) < versionParts {
				continue
			}
			if patch := leadingDigits(parts[2]); patch != "" && !yield(patch) {
				return
			}
		}
	}
}

func leadingDigits(text string) string {
	end := 0
	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	return text[:end]
}

func lineAfter(src []byte, anchors ...string) int {
	line := 1
	rest := src
	for _, anchor := range anchors {
		at := bytes.Index(rest, []byte(anchor))
		if at < 0 {
			return line
		}
		line += bytes.Count(rest[:at], []byte("\n"))
		rest = rest[at:]
	}
	return line
}
