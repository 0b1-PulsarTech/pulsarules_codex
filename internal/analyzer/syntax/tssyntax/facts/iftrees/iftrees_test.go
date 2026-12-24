package iftrees

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.IfTree
	}{
		{
			name: "else arms count once and their ifs sit one arm deeper",
			text: "function f() {\n  if (a) {\n    if (b) if (c) g();\n  } else if (d) {\n" +
				"    if (e) {}\n  } else {\n    if (h) {}\n  }\n}\n",
			want: []syntax.IfTree{{Line: 2, NestedDepths: []int{1, 2, 1, 1}, ElseArms: 2}},
		},
		{
			name: "closures, methods and switches keep the if depth",
			text: "class K {\n  m() {\n    if (a) {\n      switch (b) {\n        case 1:\n" +
				"          g(() => { if (c) {} });\n      }\n    }\n  }\n}\n",
			want: []syntax.IfTree{{Line: 3, NestedDepths: []int{1}}},
		},
		{
			name: "an if at module level is not in a function",
			text: "if (a) {\n  if (b) {}\n}\n",
		},
		{
			name: "a condition is not walked",
			text: "const f = () => {\n  if (g(() => { if (b) {} })) {}\n};\n",
			want: []syntax.IfTree{{Line: 2}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			same := func(left, right syntax.IfTree) bool {
				return left.Line == right.Line && left.ElseArms == right.ElseArms &&
					slices.Equal(left.NestedDepths, right.NestedDepths)
			}
			got := Collect(tsparse.Parse(testCase.text, core.ScriptKindTS), testCase.text)
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Fatalf("ifs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
