package nolint

import (
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type problemCase struct {
	name  string
	lang  language.ID
	body  string
	above string
	want  string
}

func runProblemCases(t *testing.T, testCases []problemCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := foreignProblem(testCase.lang, testCase.body, testCase.above)
			if got != testCase.want {
				t.Errorf("foreignProblem(%q) = %q, want %q", testCase.body, got, testCase.want)
			}
		})
	}
}

func TestForeignProblem_Python(t *testing.T) {
	t.Parallel()

	runProblemCases(t, []problemCase{
		{"python bare noqa", language.Python, "noqa", "", "bare # noqa names no rule"},
		{
			"python noqa with a code only",
			language.Python,
			"noqa: E501",
			"",
			"# noqa has no reason after a second #",
		},
		{"python noqa with a reason", language.Python, "noqa: E501  # long url", "", ""},
		{
			"python noqa with an empty reason",
			language.Python,
			"noqa: E501  #  ",
			"",
			"# noqa has no reason after a second #",
		},
		{
			"python noqa with an empty list",
			language.Python,
			"noqa:",
			"",
			"bare # noqa names no rule",
		},
		{
			"python noqa after text",
			language.Python,
			"long url  # noqa",
			"",
			"bare # noqa names no rule",
		},
		{
			"python bare type ignore",
			language.Python,
			"type: ignore",
			"",
			"bare # type: ignore names no rule",
		},
		{
			"python type ignore with a code only",
			language.Python,
			"type: ignore[attr-defined]",
			"",
			"# type: ignore has no reason after a second #",
		},
		{
			"python type ignore with a reason",
			language.Python,
			"type: ignore[attr-defined]  # stub gap",
			"",
			"",
		},
		{"python plain comment", language.Python, "noqa is a word here", "", ""},
	})
}

func TestForeignProblem_Script(t *testing.T) {
	t.Parallel()

	runProblemCases(t, []problemCase{
		{
			"ts bare disable",
			language.TypeScript,
			"eslint-disable",
			"",
			"bare eslint-disable names no rule",
		},
		{
			"ts disable with a rule only", language.TypeScript, "eslint-disable no-console", "",
			"eslint-disable has no reason after --",
		},
		{
			"ts disable with a rule and a reason",
			language.TypeScript,
			"eslint-disable no-console -- cli output",
			"",
			"",
		},
		{
			"ts disable with an empty reason",
			language.TypeScript,
			"eslint-disable no-console -- ",
			"",
			"eslint-disable has no reason after --",
		},
		{
			"ts next line bare", language.TypeScript, "eslint-disable-next-line", "",
			"bare eslint-disable-next-line names no rule",
		},
		{
			"js next line with reason only",
			language.JavaScript,
			"eslint-disable-next-line -- why",
			"",
			"bare eslint-disable-next-line names no rule",
		},
		{
			"ts next line with a rule and a reason",
			language.TypeScript,
			"eslint-disable-next-line no-x -- why",
			"",
			"",
		},
		{
			"ts ignore bare",
			language.TypeScript,
			"@ts-ignore",
			"",
			"@ts-ignore gives no description",
		},
		{"ts ignore described", language.TypeScript, "@ts-ignore: legacy typings", "", ""},
		{
			"ts expect error bare",
			language.TypeScript,
			"@ts-expect-error",
			"",
			"@ts-expect-error gives no description",
		},
		{
			"svelte script eslint bare",
			language.Svelte,
			"eslint-disable-next-line",
			"",
			"bare eslint-disable-next-line names no rule",
		},
	})
}

func TestForeignProblem_AboveReason(t *testing.T) {
	t.Parallel()

	runProblemCases(t, []problemCase{
		{
			"dart ignore with a rule only",
			language.Dart,
			"ignore: unused_element",
			"",
			"ignore has no reason comment on the line above",
		},
		{
			"dart ignore with a reason above",
			language.Dart,
			"ignore: unused_element",
			"kept for the codegen",
			"",
		},
		{"dart ignore bare", language.Dart, "ignore:", "reason", "bare ignore names no rule"},
		{
			"dart file ignore bare",
			language.Dart,
			"ignore_for_file:",
			"reason",
			"bare ignore_for_file names no rule",
		},
		{
			"dart file ignore with a rule only", language.Dart, "ignore_for_file: type=lint", "",
			"ignore_for_file has no reason comment on the line above",
		},
		{
			"dart file ignore with a reason above",
			language.Dart,
			"ignore_for_file: type=lint",
			"generated",
			"",
		},
		{
			"svelte ignore with a rule only",
			language.Svelte,
			"svelte-ignore a11y_autofocus",
			"",
			"svelte-ignore has no reason comment on the line above",
		},
		{
			"svelte ignore with a reason above",
			language.Svelte,
			"svelte-ignore a11y_autofocus",
			"dialog focus",
			"",
		},
		{
			"svelte ignore bare",
			language.Svelte,
			"svelte-ignore",
			"reason",
			"bare svelte-ignore names no rule",
		},
		{"other language", language.Rust, "noqa", "", ""},
		{"ordinary comment", language.Dart, "ignore this one", "", ""},
	})
}

func TestAnalyzer_OtherLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		src  string
		want []int
	}{
		{
			"python",
			"m.py",
			"import os\nx = 1  # noqa\ny = 2  # noqa: E501\nz = 3  # noqa: E501  # why\n",
			[]int{2, 3},
		},
		{"typescript", "m.ts", "// eslint-disable-next-line\nconst a = 1\n", []int{1}},
		{
			"javascript",
			"m.js",
			"// eslint-disable-next-line no-x\nconst a = 1\n// eslint-disable-next-line no-x -- why\n",
			[]int{1},
		},
		{
			"dart without a reason",
			"m.dart",
			"// ignore: unused_element\nvoid f() {}\n// ignore:\n",
			[]int{1, 3},
		},
		{
			"dart with a reason above",
			"m.dart",
			"// kept for codegen\n// ignore: unused_element\nvoid f() {}\n",
			nil,
		},
		{
			"dart reason two lines away",
			"m.dart",
			"// kept\n\n// ignore: unused_element\nvoid f() {}\n",
			[]int{3},
		},
		{
			"svelte",
			"m.svelte",
			"<!-- svelte-ignore a11y_autofocus -->\n<input autofocus />\n",
			[]int{1},
		},
		{
			"svelte with a reason above",
			"m.svelte",
			"<!-- dialog focus -->\n<!-- svelte-ignore a11y_autofocus -->\n<input autofocus />\n",
			nil,
		},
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
			if !equalLines(lines, testCase.want) {
				t.Fatalf("lines = %v, want %v", lines, testCase.want)
			}
		})
	}
}

func equalLines(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for idx := range got {
		if got[idx] != want[idx] {
			return false
		}
	}
	return true
}

func TestForeignProblem_AgreesWithWaiver(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		lang language.ID
		ext  string
		text string
		want bool
	}{
		{"go reason", language.Go, ".go", "//nolint:gosec // lab host", true},
		{"go list", language.Go, ".go", "//nolint:gosec,errcheck // lab host", true},
		{"go no reason", language.Go, ".go", "//nolint:gosec", false},
		{"go blank reason", language.Go, ".go", "//nolint:gosec // ", false},
		{"go no linter", language.Go, ".go", "//nolint // lab host", false},
		{"go every linter", language.Go, ".go", "//nolint:all // lab host", false},
		{"python reason", language.Python, ".py", "# noqa: S501  # lab host", true},
		{"python no reason", language.Python, ".py", "# noqa: S501", false},
		{"python dash", language.Python, ".py", "# noqa: S501 - lab host", false},
		{"python no code", language.Python, ".py", "# noqa  # lab host", false},
	}
	waiver := lexcomments.Waiver{Marker: "none", Twins: []string{"gosec", "S501"}}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			spec := language.ForExtension(testCase.ext).Comments
			comment := syntax.Comment{Line: 1, EndLine: 1, Text: testCase.text}
			message, _ := judge(testCase.lang, spec, comment, "")
			file := &syntax.File{Comments: []syntax.Comment{comment}}
			_, isWaived := waiver.At(file, spec, 1)
			if isSound := message == ""; isSound != testCase.want || isWaived != testCase.want {
				t.Fatalf("sound = %v, waived = %v, want %v", isSound, isWaived, testCase.want)
			}
		})
	}
}
