package governance

import (
	"fmt"
	"io"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func reportGovernance(out io.Writer, report findings.Report, form findings.Layout) error {
	if len(report.Findings) == 0 {
		_, _ = fmt.Fprintf(out, "governance: %s\n", report.Summary())
		writeNotRun(out, report)
		return nil
	}

	_, _ = fmt.Fprint(out, report.Text(form, ""))
	_, _ = fmt.Fprintf(out, "\n%s\n", report.Summary())
	writeNotRun(out, report)

	if report.HasErrors() {
		return command.ErrFindings
	}
	return nil
}

func writeNotRun(out io.Writer, report findings.Report) {
	if line := finding.NotRunLine(report.NotRun); line != "" {
		_, _ = fmt.Fprintf(out, "governance: %s\n", line)
	}
}
