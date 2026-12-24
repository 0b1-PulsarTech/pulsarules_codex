package governance

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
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
			if err := reportGovernance(&out, testCase.report, findings.CLI()); err != nil {
				t.Fatalf("reportGovernance: %v", err)
			}
			if out.String() != testCase.want {
				t.Errorf("output = %q, want %q", out.String(), testCase.want)
			}
		})
	}
}
