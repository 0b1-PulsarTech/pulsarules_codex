package nolint

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type reasonStyle int

const (
	reasonInline reasonStyle = iota
	reasonAbove
)

type marker struct {
	text, message, noReason string
	style                   reasonStyle
}

func eslintMarkers() []marker {
	const noReason = "eslint-disable has no reason after --"
	return []marker{
		{
			"eslint-disable-next-line",
			"bare eslint-disable-next-line names no rule",
			noReason,
			reasonInline,
		},
		{"eslint-disable-line", "bare eslint-disable-line names no rule", noReason, reasonInline},
		{"eslint-disable", "bare eslint-disable names no rule", noReason, reasonInline},
		{"@ts-ignore", "@ts-ignore gives no description", "", reasonInline},
		{"@ts-expect-error", "@ts-expect-error gives no description", "", reasonInline},
	}
}

func pythonMarkers() []marker {
	return []marker{
		{
			"noqa",
			"bare # noqa names no rule",
			"# noqa has no reason after a second #",
			reasonInline,
		},
		{
			"type: ignore", "bare # type: ignore names no rule",
			"# type: ignore has no reason after a second #", reasonInline,
		},
	}
}

func markersFor(lang language.ID) []marker {
	switch lang {
	case language.Python:
		return pythonMarkers()
	case language.TypeScript, language.JavaScript:
		return eslintMarkers()
	case language.Svelte:
		return append(eslintMarkers(), marker{
			"svelte-ignore", "bare svelte-ignore names no rule",
			"svelte-ignore has no reason comment on the line above", reasonAbove,
		})
	case language.Dart:
		return []marker{
			{
				"ignore_for_file:", "bare ignore_for_file names no rule",
				"ignore_for_file has no reason comment on the line above", reasonAbove,
			},
			{
				"ignore:", "bare ignore names no rule",
				"ignore has no reason comment on the line above", reasonAbove,
			},
		}
	}
	return nil
}

func foreignProblem(lang language.ID, body, above string) string {
	markers := markersFor(lang)
	segments := []string{body}
	if lang == language.Python {
		segments = strings.Split(body, "#")
	}
	for idx, segment := range segments {
		segment = strings.TrimSpace(segment)
		for _, candidate := range markers {
			rest, ok := strings.CutPrefix(segment, candidate.text)
			if !ok || !atBoundary(candidate, rest) {
				continue
			}
			if !candidate.names(rest) {
				return candidate.message
			}
			if !candidate.reasoned(rest, segments[idx+1:], above) {
				return candidate.noReason
			}
			return ""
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

func (candidate marker) reasoned(rest string, later []string, above string) bool {
	if candidate.style == reasonAbove {
		return above != ""
	}
	switch candidate.text {
	case "noqa", "type: ignore":
		return strings.TrimSpace(strings.Join(later, "")) != ""
	case "@ts-ignore", "@ts-expect-error":
		return true
	}
	_, reason, _ := strings.Cut(rest, " -- ")
	return strings.TrimSpace(reason) != ""
}
