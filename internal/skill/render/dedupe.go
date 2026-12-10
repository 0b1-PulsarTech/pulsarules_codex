package render

import "strings"

type repeatFilter struct {
	seen      map[string]bool
	kept      []string
	inFence   bool
	isDropped bool
	skipBlank bool
}

func dropRepeats(body string, seen map[string]bool) string {
	filter := repeatFilter{seen: seen}
	for line := range strings.SplitSeq(body, "\n") {
		filter.take(line)
	}
	return strings.TrimSpace(strings.Join(filter.kept, "\n"))
}

func (filter *repeatFilter) take(line string) {
	trimmed := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(trimmed, "```"):
		filter.inFence, filter.isDropped = !filter.inFence, false
		filter.keep(line)
	case filter.inFence:
		filter.keep(line)
	case isContinuation(line):
		if !filter.isDropped {
			filter.remember(line)
			filter.keep(line)
		}
	case trimmed == "" && filter.skipBlank:
		filter.skipBlank = false
		if len(filter.kept) > 0 && filter.kept[len(filter.kept)-1] != "" {
			filter.keep(line)
		}
	default:
		filter.entry(line)
	}
}

func (filter *repeatFilter) entry(line string) {
	key := repeatKey(line)
	filter.isDropped = key != "" && filter.seen[key] && !isNumbered(strings.TrimSpace(line))
	filter.skipBlank = filter.isDropped
	if filter.isDropped {
		return
	}
	filter.remember(line)
	filter.keep(line)
}

func (filter *repeatFilter) remember(line string) {
	if key := repeatKey(line); key != "" {
		filter.seen[key] = true
	}
}

func (filter *repeatFilter) keep(line string) { filter.kept = append(filter.kept, line) }

func isContinuation(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

func repeatKey(line string) string {
	const minRepeatedLine = 40

	trimmed := strings.TrimSpace(line)
	text := strings.Join(strings.Fields(withoutMarker(trimmed)), " ")
	if len(text) < minRepeatedLine || strings.HasPrefix(text, "#") {
		return ""
	}
	return text
}

func isNumbered(trimmed string) bool {
	digits := len(trimmed) - len(strings.TrimLeft(trimmed, "0123456789"))
	return digits > 0 && strings.HasPrefix(trimmed[digits:], ". ")
}

func withoutMarker(line string) string {
	for _, marker := range []string{"- [ ] ", "- "} {
		if rest, ok := strings.CutPrefix(line, marker); ok {
			return rest
		}
	}
	if isNumbered(line) {
		_, rest, _ := strings.Cut(line, ". ")
		return rest
	}
	return line
}
