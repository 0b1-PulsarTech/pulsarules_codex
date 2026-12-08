package governance

import (
	"encoding/json"
	"errors"
	"flag"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func TestCommand_CheckFormat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		format  string
		wantErr error
	}{
		{name: "text", format: "text"},
		{name: "unset", format: ""},
		{name: "sarif", format: "sarif"},
		{name: "unknown", format: "xml", wantErr: command.ErrUsage},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := (&Command{format: testCase.format}).checkFormat()
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("checkFormat(%q) = %v, want %v", testCase.format, err, testCase.wantErr)
			}
		})
	}
}

func TestCommand_FinishSARIF(t *testing.T) {
	t.Parallel()

	failure := finding.Finding{
		AnalyzerID: "file-size", Severity: finding.SeverityError, Message: "m", File: "a.go",
	}
	missing := finding.Unavailable{Analyzer: "ruff", Reason: "x"}
	testCases := []struct {
		name       string
		args       []string
		report     findings.Report
		wantErr    error
		wantStderr string
	}{
		{name: "clean run", wantStderr: "governance: no findings\n"},
		{
			name:       "an error finding still fails",
			report:     findings.Report{Findings: []finding.Finding{failure}},
			wantErr:    command.ErrFindings,
			wantStderr: "governance: 1 error(s), 0 warning(s), 0 info(s)\n",
		},
		{
			name: "require-tools fails on a missing tool", args: []string{"--require-tools"},
			report:  findings.Report{NotRun: []finding.Unavailable{missing}},
			wantErr: command.ErrFindings,
			wantStderr: "governance: no findings\n" +
				"governance: 1 analyzer did not run: ruff (x)\n" +
				"governance: --require-tools is set, so missing tools fail the run\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cmd := &Command{}
			flagSet := flag.NewFlagSet("governance", flag.ContinueOnError)
			cmd.Bind(flagSet)
			if err := flagSet.Parse(
				append([]string{"--format", "sarif"}, testCase.args...),
			); err != nil {
				t.Fatalf("Parse: %v", err)
			}
			var stdout, stderr strings.Builder
			err := cmd.finishSARIF(&stdout, &stderr, testCase.report)
			if !errors.Is(err, testCase.wantErr) || stderr.String() != testCase.wantStderr {
				t.Fatalf("finishSARIF() = %q, %v, want %q, %v",
					stderr.String(), err, testCase.wantStderr, testCase.wantErr)
			}
			if !json.Valid([]byte(stdout.String())) {
				t.Fatalf("stdout is not JSON: %q", stdout.String())
			}
		})
	}
}
