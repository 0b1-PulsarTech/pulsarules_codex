package governance

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func TestReportGovernance(t *testing.T) {
	t.Parallel()

	warning := finding.Finding{
		AnalyzerID: "file-size", Severity: finding.SeverityWarning, Message: "too long",
		File: "a.go", Line: 3,
	}
	failure := finding.Finding{
		AnalyzerID: "commit-lint",
		Severity:   finding.SeverityError,
		Message:    "bad",
	}
	testCases := []struct {
		name    string
		report  findings.Report
		want    string
		wantErr error
	}{
		{
			name:   "nothing found",
			report: findings.Report{},
			want:   "governance: no findings\n",
		},
		{
			name:   "nothing found but generated files were filtered",
			report: findings.Report{Suppressed: 2},
			want:   "governance: no findings, 2 suppressed in generated files\n",
		},
		{
			name:   "warnings pass",
			report: findings.Report{Findings: []finding.Finding{warning}, Suppressed: 2},
			want: "[WARNING] file-size: too long (a.go:3)\n" +
				"\n0 error(s), 1 warning(s), 0 info(s), 2 suppressed in generated files\n",
		},
		{
			name:    "an error fails",
			report:  findings.Report{Findings: []finding.Finding{failure}},
			want:    "[ERROR] commit-lint: bad\n\n1 error(s), 0 warning(s), 0 info(s)\n",
			wantErr: command.ErrFindings,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var out strings.Builder
			err := reportGovernance(&out, testCase.report, findings.CLI())
			if !errors.Is(err, testCase.wantErr) || out.String() != testCase.want {
				t.Fatalf("reportGovernance() = %q, %v, want %q, %v",
					out.String(), err, testCase.want, testCase.wantErr)
			}
		})
	}
}

func TestReportGovernance_SuppressionPhrase(t *testing.T) {
	t.Parallel()

	report := findings.Report{
		Findings: []finding.Finding{
			{AnalyzerID: "x", Severity: finding.SeverityInfo, Message: "m"},
		},
		Suppressed: 7,
	}
	var out strings.Builder
	if err := reportGovernance(&out, report, findings.CLI()); err != nil {
		t.Fatalf("reportGovernance: %v", err)
	}

	const phrase = "7 suppressed in generated files"
	if !strings.HasSuffix(out.String(), ", "+phrase+"\n") {
		t.Fatalf("cli %q must end with the phrase %q", out.String(), phrase)
	}
}

func TestCommand_Layout(t *testing.T) {
	t.Parallel()

	hits := make([]finding.Finding, 0, 3)
	for _, line := range []int{1, 2, 3} {
		hits = append(hits, finding.Finding{
			AnalyzerID: "file-size", Severity: finding.SeverityWarning,
			Message: "too long", File: "a.go", Line: line, RuleSummary: "Keep files short.",
		})
	}
	testCases := []struct {
		name string
		cmd  Command
		want string
	}{
		{
			name: "compact by default",
			cmd:  Command{maxLocations: 1},
			want: "[WARNING] file-size: 3 finding(s)\n  rule: Keep files short.\n" +
				"  a.go:1 too long\n  ... and 2 more\n",
		},
		{
			name: "full lists every finding",
			cmd:  Command{full: true, maxLocations: 1},
			want: "[WARNING] file-size: too long (a.go:1)\n  rule: Keep files short.\n" +
				"[WARNING] file-size: too long (a.go:2)\n  rule: Keep files short.\n" +
				"[WARNING] file-size: too long (a.go:3)\n  rule: Keep files short.\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := findings.Report{Findings: hits}.Text(testCase.cmd.layout(), "")
			if got != testCase.want {
				t.Fatalf("got:\n%s\nwant:\n%s", got, testCase.want)
			}
		})
	}
}
