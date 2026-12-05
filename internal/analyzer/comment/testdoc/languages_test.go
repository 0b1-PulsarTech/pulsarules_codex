package testdoc

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type languageCase struct {
	name string
	lang language.ID
	fns  []syntax.Function
	note []syntax.Comment
	want int
}

func inside(name string, lang language.ID, text string, want int) languageCase {
	return languageCase{
		name: name,
		lang: lang,
		fns:  []syntax.Function{{Name: "case", Line: 3, BodyStart: 3, BodyEnd: 8, Test: true}},
		note: []syntax.Comment{{Line: 5, EndLine: 5, Text: text, Own: true}},
		want: want,
	}
}

func languageCases() []languageCase {
	nested := inside("nested test callbacks report once", language.TypeScript, "// explain", 1)
	nested.fns = append(
		[]syntax.Function{{Name: "suite", Line: 1, BodyStart: 1, BodyEnd: 10, Test: true}},
		nested.fns...,
	)
	plain := inside("not a test function", language.Python, "# explain", 0)
	plain.fns[0].Test = false
	doc := inside("python doc above", language.Python, "# explain", 1)
	doc.note[0].Line, doc.note[0].EndLine = 2, 2
	reasoned := func(name string, lang language.ID, reason, directive string, want int) languageCase {
		result := inside(name, lang, reason, want)
		result.note = append(result.note, syntax.Comment{
			Line: 6, EndLine: 6, Text: directive, Own: true, Directive: true,
		})
		return result
	}
	return []languageCase{
		reasoned(
			"dart reason above ignore",
			language.Dart,
			"// printed on purpose",
			"// ignore: avoid_print",
			0,
		),
		reasoned(
			"ts reason above eslint",
			language.TypeScript,
			"// loaded once",
			"// eslint-disable-line x",
			0,
		),
		reasoned("go reason above nolint", language.Go, "// explain", "//nolint:gosec // why", 1),
		reasoned("dart prose above prose", language.Dart, "// explain", "// more prose", 1),
		inside("python prose inside", language.Python, "# explain", 1),
		inside("python noqa inside", language.Python, "# noqa: E501", 0),
		doc,
		inside("typescript prose inside", language.TypeScript, "// explain", 1),
		inside("typescript eslint inside", language.TypeScript, "// eslint-disable-line x", 0),
		inside("typescript ts-expect-error", language.TypeScript, "// @ts-expect-error y", 0),
		inside("dart prose inside", language.Dart, "// explain", 1),
		inside("dart ignore inside", language.Dart, "// ignore: avoid_print", 0),
		nested,
		plain,
	}
}

func TestCheckFile_AnyLanguage(t *testing.T) {
	t.Parallel()

	for _, testCase := range languageCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &syntax.File{
				Language: testCase.lang, Functions: testCase.fns, Comments: testCase.note,
			}
			got := checkFile(pass.FileChange{Path: "case_test"}, file, NewAnalyzer().reporter)
			if len(got) != testCase.want {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.want, got)
			}
		})
	}
}

func TestDescribe_Languages(t *testing.T) {
	t.Parallel()

	want := []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Dart,
	}
	if got := Describe().Languages; !slices.Equal(got, want) {
		t.Fatalf("Languages = %v, want %v", got, want)
	}
}

func TestCheckFile_DocOfNestedCallbackReportsOnce(t *testing.T) {
	t.Parallel()

	file := &syntax.File{
		Language: language.TypeScript,
		Functions: []syntax.Function{
			{Name: "suite", Line: 1, BodyStart: 1, BodyEnd: 10, Test: true},
			{Name: "case", Line: 4, BodyStart: 4, BodyEnd: 8, Test: true},
		},
		Comments: []syntax.Comment{{Line: 3, EndLine: 3, Text: "// explain", Own: true}},
	}
	got := checkFile(pass.FileChange{Path: "case_test"}, file, NewAnalyzer().reporter)
	if len(got) != 1 {
		t.Fatalf("findings = %d, want 1: %+v", len(got), got)
	}
}
