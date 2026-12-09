//go:build unix

package command

import (
	"fmt"
	"path/filepath"
	"strconv"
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

func TestRunEntrySARIFEntryConfig(t *testing.T) {
	t.Parallel()

	sarifTwoLevels := `{"version":"2.1.0","runs":[{"tool":{"driver":{"name":"t"}},"results":[` +
		`{"ruleId":"A","level":"error","message":{"text":"a"},` +
		`"locations":[{"physicalLocation":{"artifactLocation":{"uri":"a.go"},"region":{"startLine":1}}}]},` +
		`{"ruleId":"B","level":"note","message":{"text":"b"},` +
		`"locations":[{"physicalLocation":{"artifactLocation":{"uri":"a.go"},"region":{"startLine":2}}}]}]}]}`

	testCases := []struct {
		name    string
		exit    int
		exits   []int
		floor   string
		wantIDs []string
	}{
		{name: "default exit 1 reports", exit: 1, wantIDs: []string{"sarif/a", "sarif/b"}},
		{
			name:    "entry exits accept 3",
			exit:    3,
			exits:   []int{3},
			wantIDs: []string{"sarif/a", "sarif/b"},
		},
		{name: "unlisted exit fails", exit: 3, wantIDs: []string{"sarif/failed"}},
		{name: "floor drops notes", exit: 1, floor: "warning", wantIDs: []string{"sarif/a"}},
		{name: "floor error keeps one", exit: 1, floor: "error", wantIDs: []string{"sarif/a"}},
		{
			name:    "unknown floor is a config error",
			exit:    1,
			floor:   "loud",
			wantIDs: []string{"sarif/config"},
		},
	}
	index := newIndex(t)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			script := "printf '%s' '" + sarifTwoLevels + "'\nexit " + strconv.Itoa(
				testCase.exit,
			) + "\n"
			entry := pass.DelegatedCommand{
				ID: "sarif", Format: "sarif-2.1.0", Run: writeScript(t, script),
				Exits: testCase.exits, MinSeverity: testCase.floor,
			}
			got := NewAnalyzer(index).runEntry(root, nil, entry)
			var ids []string
			for _, item := range got {
				ids = append(ids, item.AnalyzerID)
			}
			if len(ids) != len(testCase.wantIDs) {
				t.Fatalf("ids = %v, want %v", ids, testCase.wantIDs)
			}
			for idx := range ids {
				if ids[idx] != testCase.wantIDs[idx] {
					t.Fatalf("ids = %v, want %v", ids, testCase.wantIDs)
				}
			}
		})
	}
}
