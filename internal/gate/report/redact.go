package report

import (
	"slices"
	"strings"
)

const redactedValue = "[redacted]"

func Redact(text string) string {
	lines := strings.Split(text, "\n")
	for index, line := range lines {
		words := strings.Split(line, " ")
		for pos, word := range words {
			words[pos] = redactWord(word)
		}
		lines[index] = strings.Join(words, " ")
	}
	return strings.Join(lines, "\n")
}

func RedactEnv(pair string) string {
	// The whole value goes: split by words, the rest of a spaced secret would stay.
	name, _, isPair := strings.Cut(pair, "=")
	if isPair && looksSecret(name) {
		return name + "=" + redactedValue
	}
	return Redact(pair)
}

func redactWord(word string) string {
	key, _, isPair := strings.Cut(word, "=")
	if isPair && looksSecret(key) {
		return key + "=" + redactedValue
	}
	return redactURLPasswords(word)
}

func redactURLPasswords(word string) string {
	parts := strings.Split(word, "://")
	for index := 1; index < len(parts); index++ {
		end := strings.IndexAny(parts[index], "/?#\"'")
		if end < 0 {
			end = len(parts[index])
		}
		at := strings.LastIndexByte(parts[index][:end], '@')
		if at < 0 {
			continue
		}
		user, _, hasPassword := strings.Cut(parts[index][:at], ":")
		if hasPassword {
			parts[index] = user + ":" + redactedValue + parts[index][at:]
		}
	}
	return strings.Join(parts, "://")
}

func looksSecret(key string) bool {
	upper := strings.ToUpper(key)
	secretWords := []string{
		"TOKEN", "SECRET", "PASS", "SENHA", "KEY", "AUTH", "CREDENTIAL", "DSN",
	}
	if strings.HasPrefix(upper, "AWS_") || slices.ContainsFunc(secretWords, func(word string) bool {
		return strings.Contains(upper, word)
	}) {
		return true
	}
	// PAT only as a whole segment, so PATH and PATTERN stay readable.
	return slices.Contains(strings.Split(upper, "_"), "PAT")
}
