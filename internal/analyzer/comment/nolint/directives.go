package nolint

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type marker struct{ text, message string }

func markersFor(lang language.ID) []marker {
	switch lang {
	case language.Python:
		return []marker{
			{"noqa", "bare # noqa names no rule"},
			{"type: ignore", "bare # type: ignore names no rule"},
		}
	case language.TypeScript, language.JavaScript:
		return []marker{
			{"eslint-disable-next-line", "bare eslint-disable-next-line names no rule"},
			{"eslint-disable-line", "bare eslint-disable-line names no rule"},
			{"eslint-disable", "bare eslint-disable names no rule"},
			{"@ts-ignore", "@ts-ignore gives no description"},
			{"@ts-expect-error", "@ts-expect-error gives no description"},
		}
	case language.Dart:
		return []marker{
			{"ignore_for_file:", "bare ignore_for_file names no rule"},
			{"ignore:", "bare ignore names no rule"},
		}
	}
	return nil
}

func foreignProblem(lang language.ID, body string) string {
	markers := markersFor(lang)
	segments := []string{body}
	if lang == language.Python {
		segments = strings.Split(body, "#")
	}
	for _, segment := range segments {
		segment = strings.TrimSpace(segment)
		for _, candidate := range markers {
			rest, ok := strings.CutPrefix(segment, candidate.text)
			if !ok || !atBoundary(candidate, rest) {
				continue
			}
			if candidate.names(rest) {
				return ""
			}
			return candidate.message
		}
	}
	return ""
}

func atBoundary(candidate marker, rest string) bool {
	if rest == "" || strings.ContainsRune(":[", rune(rest[0])) {
		return true
	}
	// Words after a Python marker are prose; the other markers take their rule names as words.
	python := candidate.text == "noqa" || candidate.text == "type: ignore"
	return !python && strings.ContainsRune(" \t", rune(rest[0]))
}

func (candidate marker) names(rest string) bool {
	rest = strings.TrimSpace(rest)
	switch candidate.text {
	case "noqa":
		tail, ok := strings.CutPrefix(rest, ":")
		return ok && strings.TrimSpace(tail) != ""
	case "type: ignore":
		inner, ok := strings.CutPrefix(rest, "[")
		inner, _, _ = strings.Cut(inner, "]")
		return ok && strings.TrimSpace(inner) != ""
	}
	list := strings.TrimSpace(strings.TrimPrefix(rest, ":"))
	list, _, _ = strings.Cut(list, " -- ")
	return list != "" && !strings.HasPrefix(list, "--")
}
