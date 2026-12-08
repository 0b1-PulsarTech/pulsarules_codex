package correction

import (
	"strings"
	"unicode"
)

func Excerpt(text, home string) string {
	const (
		excerptRunes = 120
		ellipsis     = "..."
	)
	fields := strings.Fields(text)
	for index, field := range fields {
		fields[index] = redactField(field, home)
	}
	joined := strings.Join(fields, " ")
	runes := []rune(joined)
	if len(runes) <= excerptRunes {
		return joined
	}
	return string(runes[:excerptRunes-len(ellipsis)]) + ellipsis
}

func redactField(field, home string) string {
	trimmed := strings.TrimFunc(field, isEdgePunct)
	start := strings.Index(field, trimmed)
	if trimmed == "" || start < 0 {
		return field
	}
	return field[:start] + redactCore(trimmed, home) + field[start+len(trimmed):]
}

func isEdgePunct(char rune) bool {
	return strings.ContainsRune("\"'(),;:.!?<>[]{}", char)
}

func redactCore(core, home string) string {
	switch {
	case isEmail(core):
		return "<email>"
	case home != "" && (core == home || strings.HasPrefix(core, home+"/")):
		return "~" + strings.TrimPrefix(core, home)
	case isToken(core):
		return "<token>"
	}
	return core
}

func isEmail(core string) bool {
	at := strings.IndexByte(core, '@')
	return at > 0 && strings.Contains(core[at:], ".")
}

func isToken(core string) bool {
	const (
		minPrefixed = 12
		minOpaque   = 20
	)
	for _, prefix := range []string{"sk-", "ghp_", "gho_", "github_pat_", "xox", "akia", "eyj"} {
		if strings.HasPrefix(strings.ToLower(core), prefix) && len(core) >= minPrefixed {
			return true
		}
	}
	return len(core) >= minOpaque && !strings.ContainsAny(core, "/-") && mixesLettersAndDigits(core)
}

func mixesLettersAndDigits(core string) bool {
	var hasLetter, hasDigit bool
	for _, char := range core {
		hasLetter = hasLetter || unicode.IsLetter(char)
		hasDigit = hasDigit || unicode.IsDigit(char)
	}
	return hasLetter && hasDigit
}
