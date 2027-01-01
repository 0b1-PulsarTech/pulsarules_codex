package findings

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

func Unread(units *syntax.Cache) []string {
	var unread []string
	for _, entry := range units.Failures() {
		// A missing binary is an install problem, reported as an analyzer that did not run.
		if entry.Tool != "" {
			continue
		}
		unread = append(unread, fmt.Sprintf("%d %s %s %s",
			entry.Files, entry.Language, finding.UnreadMark, printable.Reason(entry.Reason)))
	}
	return unread
}
