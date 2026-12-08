package tssyntax

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestSummarize_TypeEscapes(t *testing.T) {
	t.Parallel()

	const body = "export function parse(raw: any) {\n  return raw as Body;\n}\n"
	testCases := []struct {
		name string
		path string
		text string
		want []int
	}{
		{name: "typescript", path: "src/a.ts", text: body, want: []int{1, 2}},
		{name: "javascript has no types", path: "src/a.js", text: "function parse(raw) {}\n"},
		{
			name: "svelte script block", path: "src/A.svelte",
			text: "<script lang=\"ts\">\n" + body + "</script>\n<p>hi</p>\n", want: []int{2, 3},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeText(t, syntax.Source{Path: testCase.path}, testCase.text)
			var lines []int
			for _, escape := range got.TypeEscapes {
				lines = append(lines, escape.Line)
			}
			if !slices.Equal(lines, testCase.want) {
				t.Fatalf("TypeEscapes lines = %v, want %v", lines, testCase.want)
			}
		})
	}
}
