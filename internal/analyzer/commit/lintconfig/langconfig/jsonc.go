package langconfig

import (
	"encoding/json"
	"fmt"
	"strings"
)

func stripComments(text string) string {
	var out strings.Builder
	inString := false
	for idx := 0; idx < len(text); idx++ {
		char := text[idx]
		switch {
		case inString:
			out.WriteByte(char)
			if char == '\\' && idx+1 < len(text) {
				idx++
				out.WriteByte(text[idx])
				continue
			}
			inString = char != '"'
		case char == '"':
			inString = true
			out.WriteByte(char)
		case strings.HasPrefix(text[idx:], "//"):
			idx += lineCommentLen(text[idx:]) - 1
		case strings.HasPrefix(text[idx:], "/*"):
			idx += blockCommentLen(text[idx:]) - 1
		default:
			out.WriteByte(char)
		}
	}
	return out.String()
}

func lineCommentLen(rest string) int {
	if end := strings.IndexByte(rest, '\n'); end >= 0 {
		return end
	}
	return len(rest)
}

func blockCommentLen(rest string) int {
	if end := strings.Index(rest[2:], "*/"); end >= 0 {
		return end + len("/**/")
	}
	return len(rest)
}

func decodeJSONC(text string) (map[string]any, error) {
	var doc map[string]any
	if strings.TrimSpace(text) == "" {
		return doc, nil
	}
	if err := json.Unmarshal([]byte(dropTrailingCommas(stripComments(text))), &doc); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	return doc, nil
}

func dropTrailingCommas(text string) string {
	var out strings.Builder
	inString := false
	for idx := 0; idx < len(text); idx++ {
		char := text[idx]
		if inString {
			out.WriteByte(char)
			if char == '\\' && idx+1 < len(text) {
				idx++
				out.WriteByte(text[idx])
				continue
			}
			inString = char != '"'
			continue
		}
		if char == ',' && closesNext(text[idx+1:]) {
			continue
		}
		inString = char == '"'
		out.WriteByte(char)
	}
	return out.String()
}

func closesNext(rest string) bool {
	trimmed := strings.TrimLeft(rest, " \t\r\n")
	return trimmed != "" && (trimmed[0] == '}' || trimmed[0] == ']')
}
