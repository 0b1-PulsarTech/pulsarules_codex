package numbers

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestInAttribute(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Number
	}{
		{"plain integer", "5", []syntax.Number{{Value: "5", Line: 4}}},
		{"decimal", "scale 0.6", []syntax.Number{{Value: "0.6", Line: 4}}},
		{"unit is dropped", "24em", []syntax.Number{{Value: "24", Line: 4}}},
		{"ms unit", "300ms", []syntax.Number{{Value: "300", Line: 4}}},
		{"unknown unit is part of a word", "2x", nil},
		{"digit in a word", "h2", nil},
		{"digit after a dashed word", "far-2", nil},
		{"leading dot", ".5", nil},
		{"dollar prefix", "$5", nil},
		{"second line", "a\n b 7", []syntax.Number{{Value: "7", Line: 5}}},
		{"separator", "1_000", []syntax.Number{{Value: "1_000", Line: 4}}},
		{"trailing dot is not a fraction", "3.", []syntax.Number{{Value: "3", Line: 4}}},
		{"empty", "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := InAttribute(testCase.text, 4); !slices.Equal(got, testCase.want) {
				t.Fatalf("numbers = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
