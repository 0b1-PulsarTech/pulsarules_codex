package pyfacts

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_Partial(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		lines      []string
		want       []syntax.Span
		wantSkipFn int
	}{
		{name: "clean file", lines: []string{"def ok():", "    return 1"}},
		{
			name: "missing token",
			lines: []string{
				"def ok():",
				"    return 1",
				"",
				"def broken(:",
				"    pass",
				"",
				"def tail():",
				"    pass",
			},
			want:       []syntax.Span{{Line: 4, EndLine: 4}},
			wantSkipFn: 1,
		},
		{
			name: "error region",
			lines: []string{
				"def ok():",
				"    return 1",
				"",
				"x = = 3",
				"",
				"def tail():",
				"    pass",
			},
			want:       []syntax.Span{{Line: 4, EndLine: 4}},
			wantSkipFn: 0,
		},
		{
			name:       "error swallows a def",
			lines:      []string{"x = (1,", "def g():", "    return 1"},
			want:       []syntax.Span{{Line: 1, EndLine: 3}},
			wantSkipFn: 1,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := []byte(strings.Join(testCase.lines, "\n") + "\n")
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()
			file := Collect(tree.RootNode(), lang, source, "acme/module.py")
			if !slices.Equal(file.Partial, testCase.want) {
				t.Fatalf("partial %+v, want %+v", file.Partial, testCase.want)
			}
			kept, skipped := file.Trimmed()
			if skipped != testCase.wantSkipFn ||
				len(kept.Functions)+skipped != len(file.Functions) {
				t.Fatalf("trimmed skipped %d, want %d", skipped, testCase.wantSkipFn)
			}
		})
	}
}
