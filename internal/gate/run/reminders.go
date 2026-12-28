package run

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/lintformat"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func reminderLines(diags []lintformat.Diagnostic) string {
	const perRule, maxLines = 3, 10
	byRule := map[string][]lintformat.Diagnostic{}
	for _, diag := range diags {
		byRule[diag.Code] = append(byRule[diag.Code], diag)
	}
	var lines []string
	hidden := 0
	for _, code := range slices.Sorted(maps.Keys(byRule)) {
		rule := byRule[code]
		for index, diag := range rule {
			if index == perRule || len(lines) == maxLines {
				hidden += len(rule) - index
				break
			}
			lines = append(lines, reminderLine(diag))
		}
	}
	if hidden > 0 {
		lines = append(lines, fmt.Sprintf("... and %d more in the step log", hidden))
	}
	return strings.Join(lines, "\n")
}

func diagLine(diag lintformat.Diagnostic) string {
	label := diag.Severity.String()
	if diag.IsReminder && diag.Severity < finding.SeverityError {
		label = "reminder"
	}
	return formatDiag(diag, label)
}

func reminderLine(diag lintformat.Diagnostic) string {
	return formatDiag(diag, "reminder")
}

func formatDiag(diag lintformat.Diagnostic, label string) string {
	where := ""
	if diag.File != "" {
		where = fmt.Sprintf(" %s:%d", diag.File, diag.Line)
	}
	return fmt.Sprintf("%s [%s]%s %s", diag.Code, label, where, diag.Message)
}
