package nolint

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestForeignProblem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		lang language.ID
		body string
		want string
	}{
		{"python bare noqa", language.Python, "noqa", "bare # noqa names no rule"},
		{"python noqa with a code", language.Python, "noqa: E501", ""},
		{"python noqa with an empty list", language.Python, "noqa:", "bare # noqa names no rule"},
		{
			"python noqa after text",
			language.Python,
			"long url  # noqa",
			"bare # noqa names no rule",
		},
		{
			"python bare type ignore",
			language.Python,
			"type: ignore",
			"bare # type: ignore names no rule",
		},
		{"python type ignore with a code", language.Python, "type: ignore[attr-defined]", ""},
		{"python plain comment", language.Python, "noqa is a word here", ""},
		{
			"ts bare disable",
			language.TypeScript,
			"eslint-disable",
			"bare eslint-disable names no rule",
		},
		{"ts disable with a rule", language.TypeScript, "eslint-disable no-console", ""},
		{
			"ts next line bare", language.TypeScript, "eslint-disable-next-line",
			"bare eslint-disable-next-line names no rule",
		},
		{
			"ts next line with reason only", language.JavaScript, "eslint-disable-next-line -- why",
			"bare eslint-disable-next-line names no rule",
		},
		{
			"ts next line with a rule",
			language.TypeScript,
			"eslint-disable-next-line no-x -- why",
			"",
		},
		{"ts ignore bare", language.TypeScript, "@ts-ignore", "@ts-ignore gives no description"},
		{"ts ignore described", language.TypeScript, "@ts-ignore: legacy typings", ""},
		{
			"ts expect error bare", language.TypeScript, "@ts-expect-error",
			"@ts-expect-error gives no description",
		},
		{"dart ignore with a rule", language.Dart, "ignore: unused_element", ""},
		{"dart ignore bare", language.Dart, "ignore:", "bare ignore names no rule"},
		{
			"dart file ignore bare",
			language.Dart,
			"ignore_for_file:",
			"bare ignore_for_file names no rule",
		},
		{"dart file ignore with a rule", language.Dart, "ignore_for_file: type=lint", ""},
		{"other language", language.Rust, "noqa", ""},
		{"ordinary comment", language.Dart, "ignore this one", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := foreignProblem(testCase.lang, testCase.body); got != testCase.want {
				t.Errorf("foreignProblem(%q) = %q, want %q", testCase.body, got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_OtherLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		src  string
		want []int
	}{
		{"python", "m.py", "import os\nx = 1  # noqa\ny = 2  # noqa: E501\n", []int{2}},
		{"typescript", "m.ts", "// eslint-disable-next-line\nconst a = 1\n", []int{1}},
		{"dart", "m.dart", "// ignore: unused_element\nvoid f() {}\n// ignore:\n", []int{3}},
		{"rust has no table", "m.rs", "// noqa\nfn f() {}\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{
				Syntax: lexed(testCase.path, []byte(testCase.src)),
				ChangedFiles: []pass.FileChange{
					{Path: testCase.path, Extension: filepath.Ext(testCase.path)},
				},
			}
			var lines []int
			for _, got := range NewAnalyzer().Analyze(ctx) {
				lines = append(lines, got.Line)
			}
			if len(lines) != len(testCase.want) || len(lines) > 0 && lines[0] != testCase.want[0] {
				t.Fatalf("lines = %v, want %v", lines, testCase.want)
			}
		})
	}
}
