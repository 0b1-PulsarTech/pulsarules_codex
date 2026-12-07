package migrationdml

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

func parseMarker(body string) (string, bool) {
	token, ok := lexer.PulsarulesMarker(body)
	if !ok {
		return "", false
	}
	reason, ok := strings.CutPrefix(token, lexer.MarkerReferenceSeed)
	if !ok || (reason != "" && reason[0] != ' ' && reason[0] != '\t') {
		return "", false
	}
	return strings.TrimSpace(reason), true
}

func isDML(keyword string) bool {
	switch keyword {
	case "INSERT", "UPDATE", "DELETE", "MERGE", "TRUNCATE":
		return true
	}
	return false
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
