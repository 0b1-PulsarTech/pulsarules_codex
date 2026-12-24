package waivers

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	nestif := []string{"nestif"}
	testCases := []struct {
		name   string
		source string
		want   []syntax.Waiver
	}{
		{
			name:   "no directive",
			source: "package foo\n\n// nolint is only prose here\nfunc run() {}\n",
		},
		{
			name:   "a bare directive names no linter",
			source: "package foo\n\n//nolint\nfunc run() {}\n",
		},
		{
			name:   "above a function takes its whole body",
			source: "package foo\n\n//nolint:nestif // why\nfunc run() {\n\tif true {\n\t}\n}\n",
			want:   []syntax.Waiver{{Line: 3, EndLine: 7, Rules: nestif}},
		},
		{
			name:   "a trailing directive keeps to its line",
			source: "package foo\n\nfunc run() { //nolint:nestif\n\tif true {\n\t}\n}\n",
			want:   []syntax.Waiver{{Line: 3, EndLine: 3, Rules: nestif}},
		},
		{
			name:   "a comment group takes the statement under it",
			source: "package foo\n\nfunc run() {\n\t// nolint:NestIf\n\t// more prose\n\tif true {\n\t}\n}\n",
			want:   []syntax.Waiver{{Line: 4, EndLine: 7, Rules: nestif}},
		},
		{
			name:   "a gap under the directive breaks the link",
			source: "package foo\n\n//nolint:nestif\n\nfunc run() {\n}\n",
			want:   []syntax.Waiver{{Line: 3, EndLine: 3, Rules: nestif}},
		},
		{
			name:   "above the package clause takes the file",
			source: "//nolint:funlen, all // why\npackage foo\n\nfunc run() {\n}\n",
			want:   []syntax.Waiver{{Line: 1, EndLine: 5, Rules: []string{"funlen", "all"}}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "foo.go", testCase.source, parser.ParseComments)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			got := Collect(fset, file)
			same := func(left, right syntax.Waiver) bool {
				return left.Line == right.Line && left.EndLine == right.EndLine &&
					slices.Equal(left.Rules, right.Rules)
			}
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Fatalf("waivers = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
