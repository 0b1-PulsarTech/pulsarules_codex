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
				{Name: "WAIT", Value: "5", Millis: 5000, HasMillis: true, Exported: true},
				{Name: "_SPAN", Value: "0.5", Millis: 500, HasMillis: true},
			},
		},
		{
			name:   "an alias of another name is kept for the reader to follow",
			source: "BASE = 2\nWAIT = BASE\n",
			want: []syntax.Constant{
				{Name: "BASE", Value: "2", Millis: 2000, HasMillis: true, Exported: true},
				{Name: "WAIT", Value: "BASE", Alias: "BASE", Exported: true},
			},
		},
		{
			name:   "__all__ decides what is exported",
			source: "__all__ = ['OTHER']\nWAIT = 2\nOTHER = 3\n",
			want: []syntax.Constant{
				{Name: "WAIT", Value: "2", Millis: 2000, HasMillis: true},
				{Name: "OTHER", Value: "3", Millis: 3000, HasMillis: true, Exported: true},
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
