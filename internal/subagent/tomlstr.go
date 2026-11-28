package subagent

import (
	"fmt"
	"strings"
	"unicode"
)

func tomlBasic(text string) string {
	return `"` + escapeBasic(text, "") + `"`
}

func tomlMultiline(text string) string {
	if isLiteralSafe(text) {
		return "'''\n" + text + "'''"
	}
	return "\"\"\"\n" + escapeBasic(text, "\n\t") + "\"\"\""
}

func isLiteralSafe(text string) bool {
	if strings.Contains(text, "'''") {
		return false
	}
	for _, char := range text {
		if char != '\n' && char != '\t' && unicode.IsControl(char) {
			return false
		}
	}
	return true
}

func escapeBasic(text, raw string) string {
	var out strings.Builder
	for _, char := range text {
		switch {
		case strings.ContainsRune(raw, char):
			out.WriteRune(char)
		case char == '\\' || char == '"':
			out.WriteByte('\\')
			out.WriteRune(char)
		case char == '\n':
			out.WriteString(`\n`)
		case char == '\t':
			out.WriteString(`\t`)
		case char == '\r':
			out.WriteString(`\r`)
		case unicode.IsControl(char):
			fmt.Fprintf(&out, `\u%04X`, char)
		default:
			out.WriteRune(char)
		}
	}
	return out.String()
}
