package lintformat

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func tsgoCases() []struct {
	name, fixture string
	want          []Diagnostic
} {
	return []struct {
		name, fixture string
		want          []Diagnostic
	}{
		{
			name:    "recorded semantic errors",
			fixture: "../testdata/tsgo_semantic.txt",
			want: []Diagnostic{
				{
					Code: "ts6133", Severity: finding.SeverityError, File: "src/a.ts", Line: 1,
					Message: "'nope' is declared but its value is never read.",
				},
				{
					Code:     "ts2307",
					Severity: finding.SeverityError,
					File:     "src/a.ts",
					Line:     1,
					Message:  "Cannot find module './missing' or its corresponding type declarations.",
				},
				{
					Code: "ts2322", Severity: finding.SeverityError, File: "src/a.ts", Line: 2,
					Message: "Type 'string' is not assignable to type 'number'.",
				},
				{
					Code: "ts6133", Severity: finding.SeverityError, File: "src/a.ts", Line: 3,
					Message: "'unused' is declared but its value is never read.",
				},
				{
					Code: "ts7006", Severity: finding.SeverityError, File: "src/a.ts", Line: 4,
					Message: "Parameter 'item' implicitly has an 'any' type.",
				},
				{
					Code: "ts2322", Severity: finding.SeverityError, File: "src/b.ts", Line: 2,
					Message: "Type 'number' is not assignable to type 'string'.",
				},
			},
		},
		{
			name:    "recorded syntax error",
			fixture: "../testdata/tsgo_syntax.txt",
			want: []Diagnostic{
				{
					Code: "ts1109", Severity: finding.SeverityError, File: "src/a.ts", Line: 7,
					Message: "Expression expected.",
				},
			},
		},
	}
}

func TestDecodeTSCText_RecordedTsgo(t *testing.T) {
	t.Parallel()

	for _, testCase := range tsgoCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			recorded, err := os.ReadFile(testCase.fixture)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			got, err := DecodeTSCText(recorded)
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Fatalf("got %+v, %v, want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestRealTsgo_MatchesRecording(t *testing.T) {
	t.Parallel()

	_, err := exec.LookPath("tsgo")
	if err != nil {
		t.Skip("tsgo is not on PATH")
	}
	root := t.TempDir()
	config := `{"compilerOptions":{"strict":true,"noEmit":true,"target":"es2022",` +
		`"module":"esnext","moduleResolution":"bundler","noUnusedLocals":true},"include":["src"]}`
	files := map[string]string{
		"tsconfig.json": config,
		"src/a.ts": "import { nope } from \"./missing\";\nconst count: number = \"three\";\n" +
			"const unused = 1;\nexport function run(item) {\n  return item + count;\n}\n",
		"src/b.ts": "export const ok = 1;\nlet x: string = ok;\nexport default x;\n",
	}
	for name, content := range files {
		full := filepath.Join(root, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err = os.WriteFile(full, []byte(content), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	live := exec.CommandContext(
		t.Context(), "tsgo", "--noEmit", "--pretty", "false", "-p", ".",
	)
	live.Dir = root
	output, _ := live.Output()
	recorded, err := os.ReadFile("../testdata/tsgo_semantic.txt")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got, _ := DecodeTSCText(output)
	want, _ := DecodeTSCText(recorded)
	if !slices.Equal(got, want) {
		t.Fatalf("live tsgo %+v differs from the recording %+v", got, want)
	}
}
