package iftrees

import (
	"go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []syntax.IfTree
	}{
		{
			name: "a lone if is a tree with nothing under it",
			body: "func f() {\n\tif a {\n\t}\n}",
			want: []syntax.IfTree{{Line: 3}},
		},
		{
			name: "else arms count once and their ifs sit one arm deeper",
			body: "func f() {\n\tif a {\n\t\tif b {\n\t\t\tif c {\n\t\t\t}\n\t\t}\n" +
				"\t} else if d {\n\t\tif e {\n\t\t}\n\t} else {\n\t\tif g {\n\t\t}\n\t}\n}",
			want: []syntax.IfTree{{Line: 3, NestedDepths: []int{1, 2, 1, 1}, ElseArms: 2}},
		},
		{
			name: "loops and closures keep the if depth",
			body: "func f() {\n\tfor range x {\n\t\tif a {\n\t\t\tfor range y {\n" +
				"\t\t\t\tg(func() {\n\t\t\t\t\tif b {\n\t\t\t\t\t}\n\t\t\t\t})\n" +
				"\t\t\t}\n\t\t}\n\t}\n}",
			want: []syntax.IfTree{{Line: 4, NestedDepths: []int{1}}},
		},
		{
			name: "a condition is not walked and a package closure is not a function body",
			body: "var v = func() {\n\tif a {\n\t}\n}\n" +
				"func f() {\n\tif g(func() bool {\n\t\tif b {\n\t\t}\n\t\treturn true\n\t}) {\n\t}\n}",
			want: []syntax.IfTree{{Line: 7}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, "a.go", "package a\n"+testCase.body, 0)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			same := func(left, right syntax.IfTree) bool {
				return left.Line == right.Line && left.ElseArms == right.ElseArms &&
					slices.Equal(left.NestedDepths, right.NestedDepths)
			}
			got := Collect(fset, file)
			if !slices.EqualFunc(got, testCase.want, same) {
				t.Fatalf("ifs = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
