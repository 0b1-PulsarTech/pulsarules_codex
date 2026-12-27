package findings

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type Report struct {
	Findings   []finding.Finding
	Suppressed int
	Waived     int
	NotRun     []finding.Unavailable
	Gaps       []string
	FailOnAny  bool
	// Content the run read from the index where it differs from disk, keyed by path.
	Staged map[string][]byte
	// Syntax is the IR the run built, for a reader that needs the code around a finding.
	Syntax *syntax.Cache
}

func (report Report) HasErrors() bool {
	errors, _, _ := report.tally()
	// A finding about the change only asks for a look, and no baseline could ever record it.
	return errors > 0 || report.FailOnAny && slices.ContainsFunc(
		report.Findings, func(hit finding.Finding) bool { return !hit.IsAboutChange },
	)
}

func (report Report) Summary() string {
	if len(report.Findings) == 0 && len(report.Gaps) > 0 {
		// Never the words a caller reads as a clean run: part of the change was not judged.
		return "incomplete, nothing found in the part that was checked" + report.suppressedTail()
	}
	if len(report.Findings) == 0 {
		return "no findings" + report.suppressedTail()
	}
	errors, warnings, infos := report.tally()
	return fmt.Sprintf(
		"%d error(s), %d warning(s), %d info(s)%s",
		errors,
		warnings,
		infos,
		report.suppressedTail(),
	)
}

func (report Report) Suppression() string {
	if report.Suppressed == 0 {
		// An unfiltered run carries no "0 suppressed" tail.
		return ""
	}
	return fmt.Sprintf("%d suppressed in generated files", report.Suppressed)
}

func (report Report) suppressedTail() string {
	tail := ""
	if note := report.Suppression(); note != "" {
		tail = ", " + note
	}
	if report.Waived > 0 {
		tail += fmt.Sprintf(", %d waived", report.Waived)
	}
	return tail
}

func (report Report) tally() (errors, warnings, infos int) {
	for _, hit := range report.Findings {
		switch hit.Severity {
		case finding.SeverityError:
			errors++
		case finding.SeverityWarning:
			warnings++
		case finding.SeverityInfo:
			infos++
		}
	}
	return errors, warnings, infos
}
