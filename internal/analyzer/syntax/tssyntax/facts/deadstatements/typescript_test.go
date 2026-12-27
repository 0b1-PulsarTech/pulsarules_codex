package deadstatements

import (
	"slices"
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_TypeScriptOnly(t *testing.T) {
	t.Parallel()

	testCases := []deadCase{
		{
			name: "type alias is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  type Local = string;\n" +
				"}\n",
		},
		{
			name: "interface is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  interface Local {}\n" +
				"}\n",
		},
		{
			name: "ambient declaration is calm",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  declare const late: number;\n" +
				"}\n",
		},
		{
			name: "ambient function declaration is calm",
			text: "throw failure;\n" +
				"declare function late(): void;\n",
		},
		{
			name: "module block is read",
			text: "namespace N {\n" +
				"  throw failure;\n" +
				"  log(failure);\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitPanic, "throw")},
		},
		{
			name: "const enum is inlined where it is used",
			text: "function run() {\n" +
				"  return Mode.On;\n" +
				"  const enum Mode { Off, On }\n" +
				"}\n",
		},
		{
			name: "plain enum does not hoist its value",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  enum Mode { Off, On }\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(3, 2, syntax.ExitReturn, "return")},
		},
		{
			name: "types-only namespace is calm",
			text: "throw failure;\n" +
				"namespace Types { export interface Local {} }\n",
		},
		{
			name: "namespace with a value runs",
			text: "throw failure;\n" +
				"namespace Values { export const late = 1; }\n",
			want: []syntax.DeadStatement{deadAt(2, 1, syntax.ExitPanic, "throw")},
		},
		{
			name: "type alias before call",
			text: "function run() {\n" +
				"  return 1;\n" +
				"  type Local = string;\n" +
				"  log();\n" +
				"}\n",
			want: []syntax.DeadStatement{deadAt(4, 2, syntax.ExitReturn, "return")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := collect(t, core.ScriptKindTS, testCase.text)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("DeadStatements = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
