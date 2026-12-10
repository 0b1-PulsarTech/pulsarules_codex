package report

import "strings"

func redact(text string) string {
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

func redactWord(word string) string {
	const redactedValue = "[redacted]"
	key, _, isPair := strings.Cut(word, "=")
	if !isPair || !looksSecret(key) {
		return word
	}
	return key + "=" + redactedValue
}

func looksSecret(key string) bool {
	upper := strings.ToUpper(key)
	secretWords := []string{"TOKEN", "SECRET", "PASSWORD", "KEY", "AUTH", "CREDENTIAL"}
	for _, secretWord := range secretWords {
		if strings.Contains(upper, secretWord) {
			return true
		}
	}
	return false
}
