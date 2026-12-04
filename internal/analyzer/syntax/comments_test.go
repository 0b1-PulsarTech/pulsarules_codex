package syntax

import (
	"slices"
	"testing"
)

func TestScanComments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ext  string
		src  string
		want []Comment
	}{
		{
			name: "go line comment on its own line",
			ext:  ".go",
			src:  "package x\n// hello\nfunc f() {}\n",
			want: []Comment{{
				Line: 2, EndLine: 2, Start: 10, End: 18, Text: "// hello",
				Kind: CommentLine, Own: true,
			}},
		},
		{
			name: "trailing comment is not own",
			ext:  ".go",
			src:  "x := 1 // note\n",
			want: []Comment{{
				Line: 1, EndLine: 1, Start: 7, End: 14, Text: "// note", Kind: CommentLine,
			}},
		},
		{
			name: "multi-line block spans two lines",
			ext:  ".ts",
			src:  "const a = 1\n  /* one\n two */\n",
			want: []Comment{{
				Line: 2, EndLine: 3, Start: 14, End: 28, Text: "/* one\n two */",
				Kind: CommentBlock, Own: true,
			}},
		},
		{
			name: "build directive is flagged",
			ext:  ".go",
			src:  "//go:build linux\n\npackage x\n",
			want: []Comment{{
				Line: 1, EndLine: 1, Start: 0, End: 16, Text: "//go:build linux",
				Kind: CommentLine, Own: true, Directive: true,
			}},
		},
		{name: "comment marker inside a raw string is data", ext: ".go", src: "x := `\n// no\n`\n"},
		{
			name: "python hash comments",
			ext:  ".py",
			src:  "# one\nx = 1  # two\n",
			want: []Comment{
				{
					Line: 1, EndLine: 1, Start: 0, End: 5, Text: "# one",
					Kind: CommentLine, Own: true,
				},
				{Line: 2, EndLine: 2, Start: 13, End: 18, Text: "# two", Kind: CommentLine},
			},
		},
		{
			name: "heredoc body lines are data",
			ext:  ".tf",
			src:  "a = <<-EOF\n# one\n  EOF\n# two\n",
			want: []Comment{
				{
					Line: 4, EndLine: 4, Start: 23, End: 28, Text: "# two",
					Kind: CommentLine, Own: true,
				},
			},
		},
		{name: "unknown extension has no comments", ext: ".xyz", src: "// not a comment here\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := ScanComments(testCase.ext, []byte(testCase.src))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ScanComments(%q) = %+v, want %+v", testCase.ext, got, testCase.want)
			}
		})
	}
}
