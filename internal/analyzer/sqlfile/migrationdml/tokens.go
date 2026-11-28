package migrationdml

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const seedMarker = "reference-seed"

func parseMarker(body string) (string, bool) {
	token, ok := lexer.PulsarulesMarker(body)
	if !ok {
		return "", false
	}
	reason, ok := strings.CutPrefix(token, seedMarker)
	if !ok || (reason != "" && reason[0] != ' ' && reason[0] != '\t') {
		return "", false
	}
	return strings.TrimSpace(reason), true
}

func dollarTag(rest string) string {
	end := 1
	for end < len(rest) && isWordByte(rest[end]) && (end > 1 || !isDigit(rest[end])) {
		end++
	}
	if end < len(rest) && rest[end] == '$' {
		return rest[:end+1]
	}
	return ""
}

func isDML(keyword string) bool {
	switch keyword {
	case "INSERT", "UPDATE", "DELETE", "MERGE", "TRUNCATE":
		return true
	}
	return false
}

func isDigit(char byte) bool {
	return char >= '0' && char <= '9'
}

func isWordByte(char byte) bool {
	return char == '_' || isDigit(char) ||
		(char >= 'a' && char <= 'z') ||
		(char >= 'A' && char <= 'Z')
}

func isExplainOption(keyword string) bool {
	return keyword == "ANALYZE" || keyword == "VERBOSE"
}

func isBlockOpener(keyword string) bool {
	switch keyword {
	case "BEGIN", "THEN", "ELSE", "LOOP", "DECLARE":
		return true
	}
	return false
}
