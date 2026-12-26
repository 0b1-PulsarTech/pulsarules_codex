package gitignore

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/textline"
)

func trimLines(lines []string) []string {
	trimmed := make([]string, len(lines))
	for index, line := range lines {
		trimmed[index] = textline.Marker(line)
	}
	return trimmed
}

func dropOwned(lines, entries []string) (kept, removed []string) {
	// Lines above the marker belong to the user, so only the block below it is touched.
	start := slices.IndexFunc(lines, func(line string) bool {
		return strings.Contains(line, ownedfile.Marker)
	})
	kept = make([]string, 0, len(lines))
	for index, line := range lines {
		if index > start && start >= 0 && slices.Contains(entries, textline.Marker(line)) {
			removed = append(removed, textline.Marker(line))
			continue
		}
		kept = append(kept, line)
	}
	return kept, removed
}

func onlyMarker(lines []string) bool {
	return !slices.ContainsFunc(lines, func(line string) bool {
		return textline.Marker(line) != markerLine
	})
}
