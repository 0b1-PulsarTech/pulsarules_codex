package declarations

import (
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestConstants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []syntax.Constant
	}{
		{
			name:   "numeric module assignments only",
			source: "WAIT = 5\n_SPAN = 0.5\nSCALED = 5 * 2\nNAME = 'x'\ndef run():\n    LOCAL = 3\n",
			want: []syntax.Constant{
				{Name: "WAIT", Value: "5", Exported: true},
				{Name: "_SPAN", Value: "0.5"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict([]byte(testCase.source))
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			got := Constants(tree.RootNode(), lang, []byte(testCase.source))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("constants = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
