package governance

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func TestReportGovernance_NamesAnalyzersThatDidNotRun(t *testing.T) {
	t.Parallel()

	missing := []finding.Unavailable{
		{Analyzer: "golangci-lint", Reason: "binary not found"},
		{Analyzer: "svelte-check", Reason: "binary not found"},
	}
	warning := finding.Finding{
		AnalyzerID: "file-size", Severity: finding.SeverityWarning, Message: "too long",
		File: "a.go", Line: 3,
	}
	testCases := []struct {
		name   string
		report findings.Report
		want   string
		err    error
	}{
		{
			name:   "no findings",
			report: findings.Report{NotRun: missing},
			want: "governance: no findings\n" +
				"governance: 2 analyzers did not run: golangci-lint (binary not found), " +
				"svelte-check (binary not found)\n",
		},
		{
			name:   "an unchecked part is never a clean run",
			report: findings.Report{Gaps: []string{"go.work"}},
			err:    command.ErrUnjudged,
			want: "governance: incomplete, nothing found in the part that was checked\n" +
				"governance: not checked: go.work\n",
		},
		{
			name:   "findings",
			report: findings.Report{Findings: []finding.Finding{warning}, NotRun: missing[:1]},
			want: "[WARNING] file-size: too long (a.go:3)\n" +
				"\n0 error(s), 1 warning(s), 0 info(s)\n" +
				"governance: 1 analyzer did not run: golangci-lint (binary not found)\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			if err := reportGovernance(
				&out,
				testCase.report,
				findings.CLI(),
			); !errors.Is(
				err,
				testCase.err,
			) {
				t.Fatalf("reportGovernance() = %v, want %v", err, testCase.err)
			}
			if out.String() != testCase.want {
				t.Errorf("output = %q, want %q", out.String(), testCase.want)
			}
		})
	}
}

func TestVerdict(t *testing.T) {
	t.Parallel()

	failing := finding.Finding{AnalyzerID: "file-size", Severity: finding.SeverityError}
	warning := finding.Finding{AnalyzerID: "file-size", Severity: finding.SeverityWarning}
	gaps := []string{"go.work"}
	testCases := []struct {
		name   string
		report findings.Report
		want   int
	}{
		{name: "clean"},
		{
			name: "an error wins over an unchecked part", want: 1,
			report: findings.Report{Findings: []finding.Finding{failing}, Gaps: gaps},
		},
		{
			name: "a warning beside an unchecked part", want: 2,
			report: findings.Report{Findings: []finding.Finding{warning}, Gaps: gaps},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := verdict(testCase.report)
			if got := exitCode(err); got != testCase.want {
				t.Fatalf("exit = %d (%v), want %d", got, err, testCase.want)
			}
		})
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	return command.ExitCode(err)
}
