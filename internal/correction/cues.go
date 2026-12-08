package correction

import (
	"slices"
	"strings"
	"unicode/utf8"
)

func leadCues() []string {
	return []string{"no,", "no.", "no!", "nope", "nao,", "nao.", "nao!", "nao "}
}

func phraseCues() [][]string {
	return [][]string{
		{"don't"},
		{"dont"},
		{"do", "not"},
		{"never"},
		{"stop"},
		{"wrong"},
		{"not", "like", "that"},
		{"that's", "not"},
		{"i", "told", "you"},
		{"i", "already", "said"},
		{"nunca"},
		{"pare"},
		{"errado"},
		{"errada"},
		{"de", "novo"},
		{"ja", "falei"},
		{"ja", "disse"},
		{"te", "falei"},
		{"nao", "e", "assim"},
		{"nao", "era", "isso"},
		{"nao", "faca"},
	}
}

func IsCorrection(text string) bool {
	const maxCorrectionRunes = 500
	clean := Normalize(text)
	if clean == "" || utf8.RuneCountInString(clean) > maxCorrectionRunes {
		return false
	}
	for _, lead := range leadCues() {
		if strings.HasPrefix(clean, lead) {
			return true
		}
	}
	words := words(clean)
	for _, cue := range phraseCues() {
		if containsRun(words, cue) {
			return true
		}
	}
	return false
}

func containsRun(words, run []string) bool {
	for start := 0; start+len(run) <= len(words); start++ {
		if slices.Equal(words[start:start+len(run)], run) {
			return true
		}
	}
	return false
}
