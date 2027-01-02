package findings

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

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
	Judged Judged
}

type Judged struct {
	// All is every finding before the changed-line filter.
	All       []finding.Finding
	Analyzers []string
	// Owners maps a finding id that no analyzer is registered under to the one that reported it.
	Owners map[string]string
	Files  []string
}

func (report Report) WithoutReminders() (Report, []finding.Finding) {
	judged, reminders := report, []finding.Finding(nil)
	judged.Findings = nil
	for _, hit := range report.Findings {
		if hit.Severity != finding.SeverityReminder {
			judged.Findings = append(judged.Findings, hit)
			continue
		}
		reminders = append(reminders, hit)
	}
	return judged, reminders
}

func (report Report) WithReminders(reminders []finding.Finding) Report {
	if len(reminders) == 0 {
		return report
	}
	report.Findings = append(report.Findings, reminders...)
	slices.SortStableFunc(report.Findings, func(left, right finding.Finding) int {
		return cmp.Or(
			cmp.Compare(right.Severity, left.Severity),
			strings.Compare(left.File, right.File),
			cmp.Compare(left.Line, right.Line),
		)
	})
	return report
}

func (report Report) HasErrors() bool {
	errors, _, _ := report.tally()
	return errors > 0 || report.FailOnAny && slices.ContainsFunc(
		report.Findings, func(hit finding.Finding) bool { return !hit.IsReminder },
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
		report.reminderTail()+report.suppressedTail(),
	)
}

func (report Report) Suppression() string {
	if report.Suppressed == 0 {
		// An unfiltered run carries no "0 suppressed" tail.
		return ""
	}
	return fmt.Sprintf("%d suppressed in generated files", report.Suppressed)
}

func (report Report) reminderTail() string {
	count := 0
	for _, hit := range report.Findings {
		if hit.Severity == finding.SeverityReminder {
			count++
		}
	}
	if count == 0 {
		return ""
	}
	return fmt.Sprintf(", %d reminder(s)", count)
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
