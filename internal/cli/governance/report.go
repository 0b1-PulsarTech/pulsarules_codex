package governance

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/mergebase"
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

type analyzeFunc func(governance.Repository, governance.Request) findings.Report

func (cmd *Command) sinceMergeBase(
	run governanceRun, req governance.Request, report findings.Report, analyze analyzeFunc,
) (findings.Report, error) {
	if !cmd.newFindings || run.since == "" {
		return report, nil
	}
	result, err := mergebase.Comparison{
		Home: run.repo, Commit: run.since, LinterConfig: run.linterConfig(), Analyze: analyze,
	}.New(req, report)
	if err != nil {
		return report, fmt.Errorf("--new-findings: %w", err)
	}
	if result.Hidden > 0 {
		_, _ = fmt.Fprintf(os.Stderr,
			"governance: %d finding(s) the merge base already has are not listed\n", result.Hidden)
	}
	if line := finding.NotRunLine(result.NotRun); line != "" {
		_, _ = fmt.Fprintf(os.Stderr, "governance: at the merge base: %s\n", line)
	}
	return result.Report, nil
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
