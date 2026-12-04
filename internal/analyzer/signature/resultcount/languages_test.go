package resultcount

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestCheckFile_AnyLanguage(t *testing.T) {
	t.Parallel()

	four := []syntax.Result{{Type: "int"}, {Type: "int"}, {Type: "int"}, {Type: "int"}}
	testCases := []struct {
		name string
		file *syntax.File
		want int
	}{
		{
			"python function",
			&syntax.File{
				Language:  language.Python,
				Functions: []syntax.Function{{Name: "pairs", Line: 3, Results: four}},
			},
			1,
		},
		{
			"typescript signature",
			&syntax.File{
				Language:   language.TypeScript,
				Signatures: []syntax.Signature{{Name: "read", Line: 5, Results: four}},
			},
			1,
		},
		{
			"javascript signature",
			&syntax.File{
				Language:   language.JavaScript,
				Signatures: []syntax.Signature{{Name: "read", Line: 5, Results: four}},
			},
			1,
		},
		{
			"within the limit",
			&syntax.File{
				Language:  language.Dart,
				Functions: []syntax.Function{{Name: "pair", Line: 1, Results: four[:2]}},
			},
			0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := checkFile(
				pass.FileChange{Path: "mod"}, testCase.file, NewAnalyzer().reporter, 3,
			)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestSuggestionFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		lang language.ID
		want string
	}{
		{language.Go, "anonymous struct"},
		{language.Python, "NamedTuple"},
		{language.TypeScript, "object type"},
		{language.Svelte, "object type"},
		{language.JavaScript, "object type"},
		{language.Dart, "record with named fields"},
	}
	for _, testCase := range testCases {
		if got := suggestionFor(testCase.lang); !strings.Contains(got, testCase.want) {
			t.Errorf(
				"suggestionFor(%s) = %q, want it to mention %q",
				testCase.lang,
				got,
				testCase.want,
			)
		}
	}
}

func TestDescribe_Languages(t *testing.T) {
	t.Parallel()

	want := []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		language.Dart,
	}
	got := Describe().Languages
	if len(got) != len(want) {
		t.Fatalf("Languages = %v, want %v", got, want)
	}
	for idx := range want {
		if got[idx] != want[idx] {
			t.Fatalf("Languages = %v, want %v", got, want)
		}
	}
}
