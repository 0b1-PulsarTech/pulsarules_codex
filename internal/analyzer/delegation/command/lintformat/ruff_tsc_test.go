package lintformat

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
		want    []Diagnostic
		wantErr string
	}{
		{
			name:  "violation and syntax error",
			input: ruffOutput,
			want: []Diagnostic{
				{
					Code: "f401", Severity: finding.SeverityWarning, File: "/work/acme/app/a.py",
					Line: 1, Message: "`os` imported but unused",
					Suggestion: "Remove unused import: `os`",
				},
				{
					Severity: finding.SeverityError, File: "/work/acme/app/b.py", Line: 3,
					Message: "SyntaxError: Expected an expression",
				},
			},
		},
		{name: "clean run", input: "[]", want: []Diagnostic{}},
		{name: "not json", input: "All checks passed!", wantErr: "decode ruff json"},
		{name: "empty output", input: "", wantErr: "decode ruff json"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := DecodeRuff([]byte(testCase.input))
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

	got, err := DecodeTSCText([]byte(tscOutput))
	if err != nil {
		t.Fatalf("DecodeTSCText: %v", err)
	}
	want := []Diagnostic{
		{
			Code: "ts2322", Severity: finding.SeverityError, File: "src/a.ts", Line: 3,
			Message: "Type 'string' is not assignable to type 'number'.",
		},
		{
			Code: "ts6133", Severity: finding.SeverityWarning, File: "src/b.ts", Line: 10,
			Message: "'x' is declared but never used.",
		},
		{
			Code: "ts80001", Severity: finding.SeverityInfo, File: "src/c.ts", Line: 2,
			Message: "File is a CommonJS module.",
		},
		{
			Code: "ts5083", Severity: finding.SeverityError,
			Message: "Cannot read file '/work/acme/tsconfig.json'.",
		},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestDecodeTSCText_NoDiagnostics(t *testing.T) {
	t.Parallel()

	got, err := DecodeTSCText(nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("got %+v, %v, want none", got, err)
	}
}
