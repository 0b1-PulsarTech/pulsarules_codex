package run

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command/lintformat"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

const noTermsSummary = "no private_terms or tool terms configured"

func (runner *Runner) judge(
	step gate.Step, diags []lintformat.Diagnostic, stderr string, runErr error,
) report.Step {
	if step.Kind == gate.KindLeak {
		return judgeLeak(step, diags)
	}
	threshold, _ := finding.ParseSeverity(runner.opts.Settings.FailOn)
	var failing []string
	for _, diag := range diags {
		if diag.Severity >= threshold && !isScanNote(diag) {
			failing = append(failing, diagLine(diag))
		}
	}
	notRun := notRunLine(stderr)
	switch {
	case len(failing) > 0:
		return report.Step{
			Status: report.Fail, Tail: lastLines(strings.Join(failing, "\n")),
			Summary: fmt.Sprintf("%d findings at or above %s", len(failing), threshold),
		}
	case notRun != "" && runErr != nil:
		return report.Step{Status: report.Unavailable, Summary: notRun}
	case runErr != nil:
		return report.Step{
			Status: report.Fail, Summary: "governance exited with an error",
			Tail: lastLines(stderr),
		}
	}
	return report.Step{Status: report.Pass, Summary: "no findings"}
}

func isLeakCode(code string) bool {
	const leakCode = "history_leak"
	return code == leakCode || strings.HasSuffix(code, "_"+leakCode)
}

func isScanNote(diag lintformat.Diagnostic) bool {
	return isLeakCode(diag.Code) && strings.HasPrefix(diag.Message, "scanned ")
}

func notRunLine(stderr string) string {
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.Contains(line, "did not run:") {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

type scanCount struct {
	lines   int
	commits int
	isFound bool
}

func parseScan(message string) scanCount {
	rest, ok := strings.CutPrefix(message, "scanned ")
	fields := strings.Fields(rest)
	const wantFields, commitsField = 5, 4
	if !ok || len(fields) < wantFields || fields[1] != "added" {
		return scanCount{}
	}
	lines, linesErr := strconv.Atoi(fields[0])
	commits, commitsErr := strconv.Atoi(fields[commitsField])
	if linesErr != nil || commitsErr != nil {
		return scanCount{}
	}
	return scanCount{lines: lines, commits: commits, isFound: true}
}

func judgeLeak(step gate.Step, diags []lintformat.Diagnostic) report.Step {
	var scan scanCount
	var findings []string
	for _, diag := range diags {
		switch {
		case isScanNote(diag):
			scan = parseScan(diag.Message)
		case isLeakCode(diag.Code) && diag.Severity > finding.SeverityInfo:
			findings = append(findings, diagLine(diag))
		}
	}
	if len(findings) > 0 {
		return report.Step{
			Status: report.Fail, Summary: fmt.Sprintf("%d leak findings", len(findings)),
			Tail: lastLines(strings.Join(findings, "\n")),
		}
	}
	required := step.Options["require_scanned"] == "true"
	switch {
	case !scan.isFound && required:
		return report.Step{Status: report.Fail, Summary: noTermsSummary}
	case !scan.isFound:
		return report.Step{Status: report.Pass, Summary: noTermsSummary}
	case required && scan.lines == 0 && scan.commits > 0:
		return report.Step{
			Status: report.Fail, Summary: fmt.Sprintf(
				"scanned 0 added lines over %d commits", scan.commits),
		}
	}
	return report.Step{Status: report.Pass, Summary: fmt.Sprintf(
		"scanned %d added lines, %d commit messages", scan.lines, scan.commits)}
}
