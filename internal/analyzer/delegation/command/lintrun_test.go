//go:build unix

package command

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type lintCase struct {
	name     string
	format   string
	output   func(root string) string
	exit     int
	wantID   string
	wantFile string
	wantSev  finding.Severity
}

func runLintCases(t *testing.T, testCases []lintCase) {
	t.Helper()

	index := newIndex(t)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatalf("resolve root: %v", err)
			}
			script := fmt.Sprintf(
				"printf '%%s' '%s'\nexit %d\n",
				testCase.output(root),
				testCase.exit,
			)
			entry := pass.DelegatedCommand{
				ID: "lint", Format: testCase.format, Run: writeScript(t, script),
			}
			got := NewAnalyzer(index).runEntry(root, nil, entry)
			if len(got) != 1 {
				t.Fatalf("got %+v, want one finding", got)
			}
			type hit struct {
				id, file string
				severity finding.Severity
			}
			want := hit{testCase.wantID, testCase.wantFile, testCase.wantSev}
			if have := (hit{got[0].AnalyzerID, got[0].File, got[0].Severity}); have != want {
				t.Fatalf("got %+v, want %+v", have, want)
			}
		})
	}
}

func TestRunEntry_LintFormats(t *testing.T) {
	t.Parallel()

	runLintCases(t, []lintCase{
		{
			name:   "ruff violation inside the project",
			format: "ruff-check-json",
			output: func(root string) string {
				return fmt.Sprintf(
					`[{"code":"F401","filename":"%s/app/a.py","location":{"row":2},"message":"x"}]`,
					root,
				)
			},
			exit: 1, wantID: "lint/f401", wantFile: "app/a.py", wantSev: finding.SeverityWarning,
		},
		{
			name:   "tsc error with a relative path",
			format: "tsc-text",
			output: func(string) string {
				return "src/a.ts(3,5): error TS2322: Type mismatch.\n"
			},
			exit: 2, wantID: "lint/ts2322", wantFile: "src/a.ts", wantSev: finding.SeverityError,
		},
	})
}

func TestRunEntry_SvelteCheckFormat(t *testing.T) {
	t.Parallel()

	const format = "svelte-check-machine-verbose"
	runLintCases(t, []lintCase{
		{
			name:   "type error",
			format: format,
			output: func(string) string {
				return `1 {"type":"ERROR","filename":"src/a.svelte","start":{"line":1,"character":6},` +
					`"message":"Type mismatch.","code":2322,"source":"ts"}`
			},
			exit:     1,
			wantID:   "lint/ts2322",
			wantFile: "src/a.svelte",
			wantSev:  finding.SeverityError,
		},
		{
			name:   "compiler warning",
			format: format,
			output: func(string) string {
				return `1 {"type":"WARNING","filename":"src/a.svelte","start":{"line":4,"character":0},` +
					`"message":"No alt.","code":"a11y_missing_attribute","source":"svelte"}`
			},
			exit: 0, wantID: "lint/a11y_missing_attribute", wantFile: "src/a.svelte",
			wantSev: finding.SeverityWarning,
		},
	})
}
