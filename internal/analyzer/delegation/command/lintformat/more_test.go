package lintformat

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

type moreDecodeCase struct {
	format  string
	fixture string
	want    []Diagnostic
}

func runDecodeCases(t *testing.T, testCases []moreDecodeCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.format, func(t *testing.T) {
			t.Parallel()

			raw, err := os.ReadFile("../testdata/" + testCase.fixture)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			got, err := decoders()[testCase.format](raw)
			if err != nil || !slices.Equal(got, testCase.want) {
				t.Fatalf("got %+v, %v, want %+v", got, err, testCase.want)
			}
		})
	}
}

func TestDecodeBiomeAndShellcheck(t *testing.T) {
	t.Parallel()

	testCases := []moreDecodeCase{
		{
			"biome-json",
			"biome_lint.json",
			[]Diagnostic{
				{
					Code: "nounusedimports", Severity: finding.SeverityWarning,
					File: "src/AcmePill.svelte", Line: 2, Message: "This import is unused.",
				},
				{
					Code: "noassigninexpressions", Severity: finding.SeverityError,
					File: "src/acme_stream_lifecycle.ts", Line: 17,
					Message: "The assignment should not be in an expression.",
				},
				{
					Code:     "useliteralkeys",
					Severity: finding.SeverityInfo,
					File:     "src/acme_stream_thread.ts",
					Line:     50,
					Message:  "The computed expression can be simplified without the use of a string literal.",
				},
			},
		},
		{
			"shellcheck-json1", "shellcheck_json1.json",
			[]Diagnostic{
				{
					Code: "sc2086", Severity: finding.SeverityInfo, File: "scripts/deploy.sh",
					Line: 4, Message: "Double quote to prevent globbing and word splitting.",
				},
				{
					Code: "sc2034", Severity: finding.SeverityWarning, File: "scripts/deploy.sh",
					Line:    9,
					Message: "unused appears unused. Verify use (or export if used externally).",
				},
				{
					Code: "sc1072", Severity: finding.SeverityError, File: "scripts/run.sh",
					Line: 2, Message: "Unexpected token.",
				},
				{
					Code: "sc2250", Severity: finding.SeverityInfo, File: "scripts/run.sh",
					Line: 3, Message: "Prefer putting braces around variable references.",
				},
			},
		},
	}
	runDecodeCases(t, testCases)
}

func TestDecodeSqruffAndActionlint(t *testing.T) {
	t.Parallel()

	const sqruffFile = "tests/lint/test_fail_whitespace_before_comma.sql"

	testCases := []moreDecodeCase{
		{
			"sqruff-json", "sqruff.json",
			[]Diagnostic{
				{
					Code: "al03", Severity: finding.SeverityWarning,
					File: sqruffFile, Line: 1,
					Message: "Column expression without alias. Use explicit `AS` clause.",
				},
				{
					Code: "lt01", Severity: finding.SeverityWarning,
					File: sqruffFile, Line: 1, Message: "Unexpected whitespace before comma.",
				},
				{
					Code: "al03", Severity: finding.SeverityWarning,
					File: sqruffFile, Line: 1,
					Message: "Column expression without alias. Use explicit `AS` clause.",
				},
				{
					Code: "lt01", Severity: finding.SeverityWarning,
					File: sqruffFile, Line: 1,
					Message: `Expected single whitespace between "," and "4".`,
				},
				{
					Code: "lt12", Severity: finding.SeverityWarning,
					File: sqruffFile, Line: 1,
					Message: "Files must end with a single trailing newline.",
				},
			},
		},
		{
			"actionlint-json", "actionlint.json",
			[]Diagnostic{
				{
					Code: "expression", Severity: finding.SeverityError,
					File: ".github/workflows/ci.yml", Line: 12,
					Message: `property "nope" is not defined in object type {}`,
				},
				{
					Code: "syntax_check", Severity: finding.SeverityError,
					File: ".github/workflows/ci.yml", Line: 8,
					Message: `unexpected key "step" for "job" section`,
				},
			},
		},
	}
	runDecodeCases(t, testCases)
}

func TestDecodeSqruff_NullCode(t *testing.T) {
	t.Parallel()

	raw := `{"q.sql":[{"range":{"start":{"line":2,"character":1}},` +
		`"message":"Unparsable section.","severity":"Error","source":"sqruff","code":null}]}`
	got, err := DecodeSqruff([]byte(raw))
	want := []Diagnostic{{
		Severity: finding.SeverityWarning, File: "q.sql", Line: 2, Message: "Unparsable section.",
	}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}

func TestDecodeMoreFormats_Bad(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		format  string
		input   string
		wantErr string
	}{
		{"biome-json", "", "decode biome json"},
		{"shellcheck-json1", "oops", "decode shellcheck json1"},
		{"sqruff-json", "[]", "decode sqruff json"},
		{"actionlint-json", "{}", "decode actionlint json"},
		{"deadnix-json", "oops", "decode deadnix json"},
		{"statix-json", "[]", "decode statix json"},
		{"squawk-json", "{}", "decode squawk json"},
	}
	clean := map[string]string{
		"biome-json": `{"diagnostics":[]}`, "shellcheck-json1": `{"comments":[]}`,
		"sqruff-json": `{}`, "actionlint-json": "null",
		"deadnix-json": "", "statix-json": "", "squawk-json": "[]",
	}
	for _, testCase := range testCases {
		t.Run(testCase.format, func(t *testing.T) {
			t.Parallel()

			decode := decoders()[testCase.format]
			_, err := decode([]byte(testCase.input))
			if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, testCase.wantErr)
			}
			got, err := decode([]byte(clean[testCase.format]))
			if err != nil || len(got) != 0 {
				t.Fatalf("clean run: got %+v, %v", got, err)
			}
		})
	}
}

func decoders() map[string]func([]byte) ([]Diagnostic, error) {
	return map[string]func([]byte) ([]Diagnostic, error){
		"biome-json": DecodeBiome, "shellcheck-json1": DecodeShellcheck,
		"sqruff-json": DecodeSqruff, "actionlint-json": DecodeActionlint,
		"deadnix-json": DecodeDeadnix, "statix-json": DecodeStatix, "squawk-json": DecodeSquawk,
	}
}
