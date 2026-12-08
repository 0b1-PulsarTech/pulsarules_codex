package examplecompile

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/validate"
)

type Lang string

const (
	TypeScript Lang = "typescript"
	Python     Lang = "python"
	Dart       Lang = "dart"
)

type Example struct {
	Lang   Lang
	Text   string
	Locate func(textLine int) string
}

func langOf(tag string) (Lang, bool) {
	switch tag {
	case "ts", "typescript", "js", "javascript":
		return TypeScript, true
	case "python", "py":
		return Python, true
	case "dart":
		return Dart, true
	}
	return "", false
}

func Extract(body string, locate func(bodyLine int) string) []Example {
	var found []Example
	for _, fence := range validate.Fences(body) {
		lang, known := langOf(fence.Lang)
		if !known || slices.Contains(fence.Attrs, "nocompile") || isBad(fence) {
			continue
		}
		start := fence.Line
		found = append(found, Example{
			Lang: lang, Text: fence.Text,
			Locate: func(textLine int) string { return locate(start + textLine) },
		})
	}
	return found
}

func isBad(fence validate.Fence) bool {
	if startsBad(fence.Label) {
		return true
	}
	for line := range strings.SplitSeq(fence.Text, "\n") {
		if strings.TrimSpace(line) != "" {
			return startsBad(strings.TrimLeft(strings.TrimSpace(line), "/#- "))
		}
	}
	return false
}

func startsBad(text string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimLeft(text, "*_ ")), "bad")
}
