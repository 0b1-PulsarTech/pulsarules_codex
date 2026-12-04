package numbers

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func TestInScript(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Number
	}{
		{"call argument", "function g() { f(250); }\n", []syntax.Number{{Value: "250", Line: 1}}},
		{"second line", "\n\nfunction g() { f(7); }\n", []syntax.Number{{Value: "7", Line: 3}}},
		{"named constant", "function g() { const MAX_RETRIES = 3; }\n", nil},
		{
			"destructured constant is not exempt",
			"function g() { const { A } = f(3); }\n",
			[]syntax.Number{{Value: "3", Line: 1}},
		},
		{
			"let is not constant",
			"function g() { let LIMIT = 5; }\n",
			[]syntax.Number{{Value: "5", Line: 1}},
		},
		{"literal type", "type Port = 80;\n", nil},
		{"comment and string", "// 3\nconst text = '4';\n", nil},
		{
			"hex keeps spelling",
			"function g() { f(0x1F); }\n",
			[]syntax.Number{{Value: "0x1F", Line: 1}},
		},
		{"module call", "f(250);\n", nil},
		{"module const", "const retries = 3;\n", nil},
		{"module let", "let retries = 5;\n", nil},
		{"module as const object", "const codes = { a: 3 } as const;\n", nil},
		{"module enum member", "enum E { A = 4 }\n", nil},
		{"method body", "class A { run() { f(6); } }\n", []syntax.Number{{Value: "6", Line: 1}}},
		{
			"constructor body",
			"class A { constructor() { f(6); } }\n",
			[]syntax.Number{{Value: "6", Line: 1}},
		},
		{"arrow body", "const g = () => f(7);\n", []syntax.Number{{Value: "7", Line: 1}}},
		{"class field", "class A { size = 8; }\n", nil},
		{
			"function expression",
			"const g = function () { f(9); };\n",
			[]syntax.Number{{Value: "9", Line: 1}},
		},
		{
			"literal after a function",
			"function g() { f(2); }\nconst top = 9;\n",
			[]syntax.Number{{Value: "2", Line: 1}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := tsparse.Parse(testCase.text, core.ScriptKindTS)
			if got := InScript(root, testCase.text); !slices.Equal(got, testCase.want) {
				t.Fatalf("numbers = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
