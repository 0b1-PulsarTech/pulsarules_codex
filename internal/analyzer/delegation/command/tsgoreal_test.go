package command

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
	want          []diagnostic
} {
	return []struct {
		name, fixture string
		want          []diagnostic
	}{
		{
			name:    "recorded semantic errors",
			fixture: "testdata/tsgo_semantic.txt",
			want: []diagnostic{
				{
					code: "ts6133", severity: finding.SeverityError, file: "src/a.ts", line: 1,
					message: "'nope' is declared but its value is never read.",
				},
				{
					code:     "ts2307",
					severity: finding.SeverityError,
					file:     "src/a.ts",
					line:     1,
					message:  "Cannot find module './missing' or its corresponding type declarations.",
				},
				{
					code: "ts2322", severity: finding.SeverityError, file: "src/a.ts", line: 2,
					message: "Type 'string' is not assignable to type 'number'.",
				},
				{
					code: "ts6133", severity: finding.SeverityError, file: "src/a.ts", line: 3,
					message: "'unused' is declared but its value is never read.",
				},
				{
					code: "ts7006", severity: finding.SeverityError, file: "src/a.ts", line: 4,
					message: "Parameter 'item' implicitly has an 'any' type.",
				},
				{
					code: "ts2322", severity: finding.SeverityError, file: "src/b.ts", line: 2,
					message: "Type 'number' is not assignable to type 'string'.",
				},
			},
		},
		{
			name:    "recorded syntax error",
			fixture: "testdata/tsgo_syntax.txt",
			want: []diagnostic{
				{
					code: "ts1109", severity: finding.SeverityError, file: "src/a.ts", line: 7,
					message: "Expression expected.",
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
			got, err := decodeTSCText(recorded)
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
	recorded, err := os.ReadFile("testdata/tsgo_semantic.txt")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got, _ := decodeTSCText(output)
	want, _ := decodeTSCText(recorded)
	if !slices.Equal(got, want) {
		t.Fatalf("live tsgo %+v differs from the recording %+v", got, want)
	}
}
