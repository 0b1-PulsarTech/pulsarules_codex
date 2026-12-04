package command

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestDecodeRuffJSON(t *testing.T) {
	t.Parallel()

	const ruffOutput = `[{"cell":null,"code":"F401","filename":"/work/acme/app/a.py",` +
		`"fix":{"applicability":"safe","edits":[],"message":"Remove unused import: ` + "`os`" + `"},` +
		`"location":{"column":8,"row":1},"end_location":{"column":10,"row":1},` +
		`"message":"` + "`os`" + ` imported but unused","noqa_row":1,"url":"https://example.test/F401"},` +
		`{"cell":null,"code":null,"filename":"/work/acme/app/b.py","fix":null,` +
		`"location":{"column":1,"row":3},"message":"SyntaxError: Expected an expression"}]`

	testCases := []struct {
		name    string
		input   string
		want    []diagnostic
		wantErr string
	}{
		{
			name:  "violation and syntax error",
			input: ruffOutput,
			want: []diagnostic{
				{
					code: "f401", severity: finding.SeverityWarning, file: "/work/acme/app/a.py",
					line: 1, message: "`os` imported but unused",
					suggestion: "Remove unused import: `os`",
				},
				{
					severity: finding.SeverityError, file: "/work/acme/app/b.py", line: 3,
					message: "SyntaxError: Expected an expression",
				},
			},
		},
		{name: "clean run", input: "[]", want: []diagnostic{}},
		{name: "not json", input: "All checks passed!", wantErr: "decode ruff json"},
		{name: "empty output", input: "", wantErr: "decode ruff json"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := decodeRuffJSON([]byte(testCase.input))
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Fatalf("got %+v, %v, want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestDecodeTSCText(t *testing.T) {
	t.Parallel()

	const tscOutput = "src/a.ts(3,5): error TS2322: Type 'string' is not assignable to type " +
		"'number'.\n" +
		"  Type detail on a continuation line.\n" +
		"src/b.ts(10,1): warning TS6133: 'x' is declared but never used.\n" +
		"src/c.ts(2,2): message TS80001: File is a CommonJS module.\n" +
		"error TS5083: Cannot read file '/work/acme/tsconfig.json'.\n"

	got, err := decodeTSCText([]byte(tscOutput))
	if err != nil {
		t.Fatalf("decodeTSCText: %v", err)
	}
	want := []diagnostic{
		{
			code: "ts2322", severity: finding.SeverityError, file: "src/a.ts", line: 3,
			message: "Type 'string' is not assignable to type 'number'.",
		},
		{
			code: "ts6133", severity: finding.SeverityWarning, file: "src/b.ts", line: 10,
			message: "'x' is declared but never used.",
		},
		{
			code: "ts80001", severity: finding.SeverityInfo, file: "src/c.ts", line: 2,
			message: "File is a CommonJS module.",
		},
		{
			code: "ts5083", severity: finding.SeverityError,
			message: "Cannot read file '/work/acme/tsconfig.json'.",
		},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestLintFormatsReportingExits(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		format string
		exit   int
		want   bool
	}{
		{"ruff-check-json", 0, false},
		{"ruff-check-json", 1, true},
		{"ruff-check-json", 2, false},
		{"tsc-text", 0, false},
		{"tsc-text", 1, true},
		{"tsc-text", 2, true},
		{"tsc-text", 3, false},
	}
	for _, testCase := range testCases {
		kind := formats()[testCase.format]
		if got := slices.Contains(kind.reportingExits, testCase.exit); got != testCase.want {
			t.Errorf("%s exit %d reporting = %v, want %v",
				testCase.format, testCase.exit, got, testCase.want)
		}
	}
}

func TestDecodeTSCText_NoDiagnostics(t *testing.T) {
	t.Parallel()

	got, err := decodeTSCText(nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %+v, %v, want none", got, err)
	}
}
