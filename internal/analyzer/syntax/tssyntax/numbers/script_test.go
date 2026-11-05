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
		{"call argument", "f(250);\n", []syntax.Number{{Value: "250", Line: 1}}},
		{"second line", "\n\nf(7);\n", []syntax.Number{{Value: "7", Line: 3}}},
		{"named constant", "const MAX_RETRIES = 3;\n", nil},
		{
			"destructured constant is not exempt",
			"const { A } = f(3);\n",
			[]syntax.Number{{Value: "3", Line: 1}},
		},
		{"exported named constant", "export const LIMIT = { a: 5 };\n", nil},
		{"let is not constant", "let LIMIT = 5;\n", []syntax.Number{{Value: "5", Line: 1}}},
		{"literal type", "type Port = 80;\n", nil},
		{"enum member", "enum E { A = 4 }\n", []syntax.Number{{Value: "4", Line: 1}}},
		{"comment and string", "// 3\nconst text = '4';\n", nil},
		{"hex keeps spelling", "f(0x1F);\n", []syntax.Number{{Value: "0x1F", Line: 1}}},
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
