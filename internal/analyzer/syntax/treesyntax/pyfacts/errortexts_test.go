package pyfacts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type pythonErrorTextCase struct {
	name  string
	lines []string
	want  []syntax.ErrorText
}

func pythonErrorTextCases() []pythonErrorTextCase {
	return slices.Concat(pythonTextFormCases(), pythonOtherCases(), pythonFix2Cases())
}

func TestCollectErrorTextsPython(t *testing.T) {
	t.Parallel()

	testCases := pythonErrorTextCases()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, testCase.lines...).ErrorTexts
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ErrorTexts = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
