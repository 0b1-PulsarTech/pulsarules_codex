package resultcount

import (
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
