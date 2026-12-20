package golangcilint

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestParseOutput_ConfigInTools(t *testing.T) {
	t.Parallel()

	const project = "/work/acme"
	testCases := []struct {
		name         string
		config       string
		filename     string
		wantFile     string
		wantSeverity finding.Severity
	}{
		{
			"config in tools climbs back in", "/work/acme/tools/.golangci.yml",
			"../internal/foo.go", "internal/foo.go", finding.SeverityWarning,
		},
		{
			"config in tools names its own dir", "/work/acme/tools/.golangci.yml",
			"cfg/foo.go", "tools/cfg/foo.go", finding.SeverityWarning,
		},
		{
			"config at the root keeps the path", "/work/acme/.golangci.yml",
			"internal/foo.go", "internal/foo.go", finding.SeverityWarning,
		},
		{
			"no config keeps the path", "", "internal/foo.go",
			"internal/foo.go", finding.SeverityWarning,
		},
		{
			"still outside after resolution", "/work/acme/tools/.golangci.yml",
			"../../gone/foo.go", "../../gone/foo.go", finding.SeverityError,
		},
		{
			"absolute inside the project", "/work/acme/tools/.golangci.yml",
			"/work/acme/internal/foo.go", "internal/foo.go", finding.SeverityWarning,
		},
		{
			"absolute outside the project", "/work/acme/tools/.golangci.yml",
			"/opt/acme/foo.go", "/opt/acme/foo.go", finding.SeverityError,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stdout := `{"Issues":[{"FromLinter":"a","Text":"x",` +
				`"Pos":{"Filename":"` + testCase.filename + `","Line":7}}]}`
			roots := newLintRoots(project, testCase.config)
			got := NewAnalyzer(
				"",
				withoutVXC(),
			).parseOutput(process.Result{Stdout: stdout}, nil, roots)
			if len(got) != 1 {
				t.Fatalf("got %d findings, want 1: %+v", len(got), got)
			}
			if got[0].File != testCase.wantFile || got[0].Severity != testCase.wantSeverity {
				t.Fatalf("got %s %v, want %s %v",
					got[0].File, got[0].Severity, testCase.wantFile, testCase.wantSeverity)
			}
		})
	}
}
