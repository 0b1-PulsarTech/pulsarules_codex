package lexcomments

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type runCase struct {
	name string
	ext  string
	src  string
	want [][]Line
}

func layoutCases() []runCase {
	return []runCase{
		{
			name: "consecutive line comments form one run",
			ext:  ".go",
			src:  "// a\n// b\n",
			want: [][]Line{{{No: 1, Text: "// a"}, {No: 2, Text: "// b"}}},
		},
		{
			name: "a blank line splits the runs",
			ext:  ".go",
			src:  "// a\n\n// b\n",
			want: [][]Line{{{No: 1, Text: "// a"}}, {{No: 3, Text: "// b"}}},
		},
		{
			name: "code between comments splits the runs",
			ext:  ".go",
			src:  "// a\nx := 1\n// b\n",
			want: [][]Line{{{No: 1, Text: "// a"}}, {{No: 3, Text: "// b"}}},
		},
		{
			name: "trailing comment breaks the run and is not a line",
			ext:  ".go",
			src:  "// a\nx := 1 // t\n// b\n",
			want: [][]Line{{{No: 1, Text: "// a"}}, {{No: 3, Text: "// b"}}},
		},
		{
			name: "block comment contributes every line",
			ext:  ".ts",
			src:  "/* a\n b\n c */\n",
			want: [][]Line{{
				{No: 1, Text: "/* a"}, {No: 2, Text: " b"}, {No: 3, Text: " c */"},
			}},
		},
	}
}

func directiveCases() []runCase {
	return []runCase{
		{
			name: "directive line is skipped without breaking the run",
			ext:  ".go",
			src:  "// a\n//nolint:x\n// b\n",
			want: [][]Line{{
				{No: 1, Text: "// a"},
				{No: 2, Text: "//nolint:x", Skip: true},
				{No: 3, Text: "// b"},
			}},
		},
		{
			name: "exempt header block is skipped whole",
			ext:  ".ts",
			src:  "/* eslint-disable\n no-console */\n// a\n",
			want: [][]Line{{
				{No: 1, Text: "/* eslint-disable", Skip: true},
				{No: 2, Text: " no-console */", Skip: true},
				{No: 3, Text: "// a"},
			}},
		},
		{
			name: "hand block opened after a closed directive keeps the shared line",
			ext:  ".ts",
			src:  "/* eslint-disable */ /* hand\n one */\n",
			want: [][]Line{{
				{No: 1, Text: "/* eslint-disable */"}, {No: 2, Text: " one */"},
			}},
		},
		{
			name: "directive after a closed directive stays skipped",
			ext:  ".ts",
			src:  "/* eslint-disable */ /* global a,\n b */\n",
			want: [][]Line{{
				{No: 1, Text: "/* eslint-disable */", Skip: true}, {No: 2, Text: " b */"},
			}},
		},
	}
}

func TestRuns(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(layoutCases(), directiveCases()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Runs(syntax.ScanComments(testCase.ext, []byte(testCase.src)))
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("Runs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
