package governance

import (
	"errors"
	"flag"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func TestCommand_Finish_RequireTools(t *testing.T) {
	t.Parallel()

	missing := findings.Report{NotRun: []finding.Unavailable{{Analyzer: "ruff", Reason: "x"}}}
	testCases := []struct {
		name    string
		args    []string
		report  findings.Report
		wantErr error
		wantOut string
	}{
		{
			name: "default stays non-failing but visible", report: missing,
			wantOut: "governance: no findings\ngovernance: 1 analyzer did not run: ruff (x)\n",
		},
		{
			name: "flag fails on a missing tool", args: []string{"--require-tools"},
			report: missing, wantErr: command.ErrFindings,
			wantOut: "governance: no findings\ngovernance: 1 analyzer did not run: ruff (x)\n" +
				"governance: --require-tools is set, so missing tools fail the run\n",
		},
		{
			name: "flag passes when every tool ran", args: []string{"--require-tools"},
			wantOut: "governance: no findings\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cmd := &Command{}
			flagSet := flag.NewFlagSet("governance", flag.ContinueOnError)
			cmd.Bind(flagSet)
			if err := flagSet.Parse(testCase.args); err != nil {
				t.Fatalf("Parse: %v", err)
			}
			var out strings.Builder
			err := cmd.finish(&out, testCase.report)
			if !errors.Is(err, testCase.wantErr) || out.String() != testCase.wantOut {
				t.Fatalf("finish() = %q, %v, want %q, %v",
					out.String(), err, testCase.wantOut, testCase.wantErr)
			}
		})
	}
}
