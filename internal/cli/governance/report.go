package governance

import (
	"errors"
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
		return verdict(report)
	}

	_, _ = fmt.Fprint(out, report.Text(form, ""))
	_, _ = fmt.Fprintf(out, "\n%s\n", report.Summary())
	writeNotRun(out, report)

	return verdict(report)
}

func verdict(report findings.Report) error {
	switch {
	case report.HasErrors():
		return command.ErrFindings
	case len(report.Gaps) > 0:
		return fmt.Errorf("%w: part of the change was not checked", command.ErrUnjudged)
	}
	return nil
}

func (cmd *Command) finish(out io.Writer, report findings.Report) error {
	return errors.Join(
		reportGovernance(out, report, cmd.layout()), cmd.requireToolsErr(out, report),
	)
}

func (cmd *Command) requireToolsErr(out io.Writer, report findings.Report) error {
	if !cmd.requireTools || len(report.NotRun) == 0 {
		return nil
	}
	_, _ = fmt.Fprintln(out, "governance: --require-tools is set, so missing tools fail the run")
	return command.ErrFindings
}

func writeNotRun(out io.Writer, report findings.Report) {
	for _, gap := range report.Gaps {
		_, _ = fmt.Fprintf(out, "governance: not checked: %s\n", gap)
	}
	if line := finding.NotRunLine(report.NotRun); line != "" {
		_, _ = fmt.Fprintf(out, "governance: %s\n", line)
	}
}
