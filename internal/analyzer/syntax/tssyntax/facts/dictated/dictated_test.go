package dictated

import (
	"slices"
	"strings"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

type bindingWant struct {
	Name     string
	Dictated bool
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []bindingWant
	}{
		{
			name: "object destructuring dictates unrenamed fields",
			text: "function f(r: R) { const { chatId, voter } = r; use(chatId, voter); }",
			want: []bindingWant{{"r", false}, {"chatId", true}, {"voter", true}},
		},
		{
			name: "a parameter returned as a shorthand property is dictated",
			text: "function f(chatId: string) { return { chatId }; }",
			want: []bindingWant{{"chatId", true}},
		},
		{
			name: "renamed object bindings are not dictated",
			text: "function f(r: R) { const { id: chatId } = r; use(chatId); }",
			want: []bindingWant{{"r", false}, {"chatId", false}},
		},
		{
			name: "a function expression chosen name is not dictated by shorthand",
			text: "const parseUrl = (v: string) => v; export const api = { parseUrl };",
			want: []bindingWant{{"parseUrl", false}, {"v", false}, {"api", false}},
		},
		{
			name: "a same-named binding in another function is not dictated",
			text: "function a() { const chatId = x(); use(chatId); } " +
				"function b(chatId: string) { return { chatId }; }",
			want: []bindingWant{{"chatId", false}, {"chatId", true}},
		},
		{
			name: "a shorthand of an inner parameter does not dictate the outer binding",
			text: "function f() { const chatId = x(); " +
				"return items.map((chatId) => ({ chatId })); }",
			want: []bindingWant{{"chatId", false}, {"chatId", true}},
		},
		{
			name: "props component bindings are chosen by the component",
			text: "let { userId }: Props = $props();",
			want: []bindingWant{{"userId", false}},
		},
		{
			name: "a shorthand before its declaration still dictates it",
			text: "function f() { const g = () => ({ chatId }); " +
				"const chatId = x(); return g; }",
			want: []bindingWant{{"g", false}, {"chatId", true}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := tsparse.Parse(testCase.text, core.ScriptKindTS)
			gotMap := Collect(root)
			var got []bindingWant
			for _, node := range bindingNames(root.AsNode()) {
				got = append(got, bindingWant{node.Text(), gotMap[node]})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("dictated\n got %+v\nwant %+v", got, testCase.want)
			}
			if want := countDictated(testCase.want); len(gotMap) != want {
				t.Fatalf("dictated map has %d entries, want %d", len(gotMap), want)
			}
		})
	}
}

func TestCollectDeepTreeDoesNotRecurse(t *testing.T) {
	t.Parallel()

	text := "const a = " + strings.Repeat("(", 60_000) + "1" + strings.Repeat(")", 60_000) + ";"
	got := Collect(tsparse.Parse(text, core.ScriptKindTS))
	if len(got) != 0 {
		t.Fatalf("dictated = %d entries, want none", len(got))
	}
}

func TestIsThisParam(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []bool
	}{
		{"this then value", "function f(this: T, value: U) {}", []bool{true, false}},
		{"single this", "function g(this: T) {}", []bool{true}},
		{"plain parameter", "function h(value: T) {}", []bool{false}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := tsparse.Parse(testCase.text, core.ScriptKindTS)
			params := parameterNodes(root.AsNode())
			if len(params) != len(testCase.want) {
				t.Fatalf("found %d params, want %d", len(params), len(testCase.want))
			}
			for idx, param := range params {
				if got := IsThisParam(param); got != testCase.want[idx] {
					t.Fatalf("IsThisParam(param %d) = %v, want %v", idx, got, testCase.want[idx])
				}
			}
		})
	}
}

func parameterNodes(root *ast.Node) []*ast.Node {
	var found []*ast.Node
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		if node.Kind == ast.KindParameter {
			found = append(found, node)
		}
		node.ForEachChild(visit)
		return false
	}
	root.ForEachChild(visit)
	return found
}

func bindingNames(root *ast.Node) []*ast.Node {
	var found []*ast.Node
	var visit ast.Visitor
	visit = func(node *ast.Node) bool {
		switch node.Kind {
		case ast.KindVariableDeclaration, ast.KindParameter:
			collectName(node.Name(), &found)
		}
		node.ForEachChild(visit)
		return false
	}
	root.ForEachChild(visit)
	return found
}

func collectName(name *ast.Node, out *[]*ast.Node) {
	if name == nil {
		return
	}
	switch name.Kind {
	case ast.KindIdentifier:
		*out = append(*out, name)
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		for _, element := range name.Elements() {
			if element.Kind == ast.KindBindingElement {
				collectName(element.Name(), out)
			}
		}
	}
}

func countDictated(want []bindingWant) int {
	count := 0
	for _, item := range want {
		if item.Dictated {
			count++
		}
	}
	return count
}
