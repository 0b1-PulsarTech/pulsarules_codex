package golangcilint

import (
	"fmt"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestParseOutput_Positionless(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		text         string
		severity     string
		filename     string
		wantFile     string
		wantMessage  string
		wantSeverity finding.Severity
	}{
		{
			name: "a package prefix is named", text: "example.test/acme/pkg: undefined: Thing",
			severity: "error",
			wantMessage: "no position (package load failure?): " +
				"example.test/acme/pkg: undefined: Thing",
			wantSeverity: finding.SeverityError,
		},
		{
			name: "a hash header becomes the package",
			text: "# example.test/acme/pkg\nundefined: Thing", severity: "error",
			wantMessage: "no position (package load failure?): " +
				"example.test/acme/pkg: undefined: Thing",
			wantSeverity: finding.SeverityError,
		},
		{
			name: "a hash header with spaces is not a package",
			text: "# header with spaces\nbody", severity: "error",
			wantMessage:  "no position (package load failure?): # header with spaces\nbody",
			wantSeverity: finding.SeverityError,
		},
		{
			name: "no package is named", text: "could not load export data",
			severity: "error",
			wantMessage: "no position (package load failure?): " +
				"could not load export data",
			wantSeverity: finding.SeverityError,
		},
		{
			name: "an empty severity is a warning", text: "could not load export data",
			wantMessage: "no position (package load failure?): " +
				"could not load export data",
			wantSeverity: finding.SeverityWarning,
		},
		{
			name: "a positioned issue is unchanged", text: "pkg: not a location",
			severity: "error", filename: "a.go", wantFile: "a.go",
			wantMessage: "pkg: not a location", wantSeverity: finding.SeverityError,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stdout := fmt.Sprintf(
				`{"Issues":[{"FromLinter":"typecheck","Text":%q,"Severity":%q,`+
					`"Pos":{"Filename":%q,"Line":0}}]}`,
				testCase.text, testCase.severity, testCase.filename,
			)
			roots := newLintRoots("/work/acme", "")

			got := NewAnalyzer(
				"",
				withoutVXC(),
			).parseOutput(process.Result{Stdout: stdout}, nil, roots)

			if len(got) != 1 {
				t.Fatalf("got %d findings, want 1: %+v", len(got), got)
			}
			if got[0].File != testCase.wantFile || got[0].Message != testCase.wantMessage {
				t.Errorf("File, Message = %q, %q; want %q, %q",
					got[0].File, got[0].Message, testCase.wantFile, testCase.wantMessage)
			}
			if got[0].Severity != testCase.wantSeverity {
				t.Errorf("Severity = %v, want %v", got[0].Severity, testCase.wantSeverity)
			}
		})
	}
}
