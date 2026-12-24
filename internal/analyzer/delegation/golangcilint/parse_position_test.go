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
		wantLine     int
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
			name: "a compile error is an error even with no severity",
			text: "could not load export data",
			wantMessage: "no position (package load failure?): " +
				"could not load export data",
			wantSeverity: finding.SeverityError,
		},
		{
			name:     "a package error moves to the file that breaks",
			text:     ": # acme/dep\ndep/broke.go:3:29: cannot use 1",
			filename: "dep/a_gen.go", wantFile: "dep/broke.go", wantLine: 3,
			wantMessage:  ": # acme/dep\ndep/broke.go:3:29: cannot use 1",
			wantSeverity: finding.SeverityError,
		},
		{
			name:     "a package error without a place stays on its file",
			text:     ": # acme/dep\nimport cycle not allowed",
			filename: "dep/a.go", wantFile: "dep/a.go",
			wantMessage:  ": # acme/dep\nimport cycle not allowed",
			wantSeverity: finding.SeverityError,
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
			roots := newLintRoots(lintTarget{project: "/work/acme", module: "/work/acme"}, "")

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
			if got[0].Line != testCase.wantLine || !got[0].IsBuildError {
				t.Errorf("Line, IsBuildError = %d, %v; want %d, true",
					got[0].Line, got[0].IsBuildError, testCase.wantLine)
			}
			if got[0].Severity != testCase.wantSeverity {
				t.Errorf("Severity = %v, want %v", got[0].Severity, testCase.wantSeverity)
			}
		})
	}
}
