package pass

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestContext_EachUnit_ParseError(t *testing.T) {
	t.Parallel()

	const parserNeeds = syntax.CapFunctions | syntax.CapNames
	testCases := []struct {
		name  string
		needs syntax.Caps
		caps  syntax.Caps
		want  []string
	}{
		{
			name: "lexer-only needs keep the broken file", needs: syntax.CapComments,
			want: []string{"a.go", "b.go"},
		},
		{
			name: "parser needs drop the broken file", needs: parserNeeds, caps: parserNeeds,
			want: []string{"b.go"},
		},
		{
			name: "mixed needs drop the broken file", needs: parserNeeds | syntax.CapComments,
			caps: parserNeeds, want: []string{"b.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			provider := unitProvider{
				caps:   map[string]syntax.Caps{"a.go": testCase.caps, "b.go": testCase.caps},
				broken: map[string]string{"a.go": "broken"},
			}
			ctx := &Context{ChangedFiles: changedGo("a.go", "b.go")}
			read := func(string) ([]byte, bool) { return nil, true }
			ctx.Syntax = syntax.NewCache(
				[]syntax.Provider{provider},
				syntax.Corpus{
					Sources: []syntax.Source{{Path: "a.go"}, {Path: "b.go"}}, Read: read,
				},
			)
			got := ctx.EachUnit(
				testCase.needs,
				func(fc FileChange, _ *syntax.File) []finding.Finding { return echoSource(fc, nil) },
			)
			if !slices.Equal(findingFiles(got), testCase.want) {
				t.Fatalf("EachUnit() files = %v, want %v", findingFiles(got), testCase.want)
			}
		})
	}
}
