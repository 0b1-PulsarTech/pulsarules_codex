package expiry

import (
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

type verdict int

const (
	verdictNone verdict = iota
	verdictLive
	verdictExpired
	verdictMalformed
)

func markerWords(lang language.ID) []string {
	switch lang {
	case language.Go:
		return []string{"nolint"}
	case language.Python:
		return []string{"noqa", "type: ignore"}
	case language.TypeScript, language.JavaScript:
		return []string{"eslint-disable", "biome-ignore", "@ts-expect-error", "@ts-ignore"}
	case language.Svelte:
		return []string{
			"eslint-disable", "biome-ignore", "@ts-expect-error", "@ts-ignore", "svelte-ignore",
		}
	case language.Dart:
		return []string{"ignore_for_file:", "ignore:"}
	}
	return nil
}

func isSuppression(lang language.ID, body string) bool {
	segments := []string{body}
	if lang == language.Python {
		segments = strings.Split(body, "#")
	}
	words := markerWords(lang)
	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		if _, ok := lexer.PulsarulesMarker(segment); ok {
			return true
		}
		for _, word := range words {
			rest, ok := strings.CutPrefix(segment, word)
			if ok && atBoundary(rest) {
				return true
			}
		}
	}
	return false
}

func atBoundary(rest string) bool {
	return rest == "" || strings.ContainsRune(" \t:[-", rune(rest[0]))
}

func judge(body string, today time.Time) verdict {
	raw, found := untilValue(body)
	if !found {
		return verdictNone
	}
	date, err := time.Parse(time.DateOnly, raw)
	if err != nil {
		return verdictMalformed
	}
	if date.Before(time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)) {
		return verdictExpired
	}
	return verdictLive
}

func untilValue(body string) (string, bool) {
	const untilKey = "until:"

	from := 0
	for {
		at := strings.Index(body[from:], untilKey)
		if at < 0 {
			return "", false
		}
		at += from
		from = at + len(untilKey)
		if at > 0 && !strings.ContainsRune(" \t#(,;", rune(body[at-1])) {
			continue
		}
		fields := strings.Fields(strings.TrimLeft(body[from:], " \t"))
		if len(fields) == 0 {
			return "", true
		}
		return strings.TrimRight(fields[0], ",;.)"), true
	}
}
