package iftrees

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		lines []string
		want  []syntax.IfTree
	}{
		{
			name: "elif and else count once and their ifs sit one arm deeper",
			lines: []string{
				"def f():",
				"    if a:",
				"        if b:",
				"            if c:",
				"                pass",
				"    elif d:",
				"        if e:",
				"            pass",
				"    else:",
				"        if g:",
				"            pass",
			},
			want: []syntax.IfTree{{Line: 2, NestedDepths: []int{1, 2, 1, 1}, ElseArms: 2}},
		},
		{
			name: "loops and nested defs keep the if depth",
			lines: []string{
				"class K:",
				"    def f(self):",
				"        for x in y:",
				"            if a:",
				"                def g():",
				"                    if b:",
				"                        pass",
				"            else:",
				"                pass",
			},
			want: []syntax.IfTree{{Line: 4, NestedDepths: []int{1}, ElseArms: 1}},
		},
		{
			name:  "an if at module level is not in a function",
			lines: []string{"if a:", "    if b:", "        pass"},
		},
		{
			name: "a loop else is not an arm of an if",
			lines: []string{
				"def f():",
				"    if a:",
				"        for x in y:",
				"            pass",
				"        else:",
				"            pass",
			},
			want: []syntax.IfTree{{Line: 2}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			lang := python.Language()
			source := []byte(strings.Join(testCase.lines, "\n") + "\n")
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()

			same := func(left, right syntax.IfTree) bool {
				return left.Line == right.Line && left.ElseArms == right.ElseArms &&
					slices.Equal(left.NestedDepths, right.NestedDepths)
			}
			got := Collect(tree.RootNode(), lang)
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Fatalf("ifs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
