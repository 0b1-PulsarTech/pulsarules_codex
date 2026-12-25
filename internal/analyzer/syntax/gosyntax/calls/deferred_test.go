package calls

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectCalls_DeferredInLoop(t *testing.T) {
	t.Parallel()

	const head = "package p\n\nfunc run(xs []int, ys []int, ok bool) {\n"
	testCases := []struct {
		name string
		body string
		want bool
	}{
		{"defer in range loop", "\tfor range xs {\n\t\tdefer mark()\n\t}\n", true},
		{
			"defer in for loop",
			"\tfor index := 0; index < len(xs); index++ {\n\t\tdefer mark()\n\t}\n",
			true,
		},
		{
			"defer inside if in loop",
			"\tfor range xs {\n\t\tif ok {\n\t\t\tdefer mark()\n\t\t}\n\t}\n",
			true,
		},
		{
			"defer inside switch in loop",
			"\tfor range xs {\n\t\tswitch {\n\t\tcase ok:\n\t\t\tdefer mark()\n\t\t}\n\t}\n",
			true,
		},
		{
			"defer inside select in loop",
			"\tfor range xs {\n\t\tselect {\n\t\tdefault:\n\t\t\tdefer mark()\n\t\t}\n\t}\n",
			true,
		},
		{
			"defer inside plain block in loop",
			"\tfor range xs {\n\t\t{\n\t\t\tdefer mark()\n\t\t}\n\t}\n",
			true,
		},
		{"defer in infinite loop", "\tfor {\n\t\tdefer mark()\n\t}\n", true},
		{
			"defer in closure called in loop",
			"\tfor range xs {\n\t\tfunc() {\n\t\t\tdefer mark()\n\t\t}()\n\t}\n",
			false,
		},
		{
			"defer in goroutine closure in loop",
			"\tfor range xs {\n\t\tgo func() {\n\t\t\tdefer mark()\n\t\t}()\n\t}\n",
			false,
		},
		{
			"defer in closure passed to call",
			"\tfor range xs {\n\t\tcall(func() {\n\t\t\tdefer mark()\n\t\t})\n\t}\n",
			false,
		},
		{"defer before loop", "\tdefer mark()\n\tfor range xs {\n\t}\n", false},
		{"defer after loop", "\tfor range xs {\n\t}\n\tdefer mark()\n", false},
		{"last statement return", "\tfor range xs {\n\t\tdefer mark()\n\t\treturn\n\t}\n", false},
		{
			"last statement panic",
			"\tfor range xs {\n\t\tdefer mark()\n\t\tpanic(\"boom\")\n\t}\n",
			false,
		},
		{"last statement break", "\tfor range xs {\n\t\tdefer mark()\n\t\tbreak\n\t}\n", false},
		{
			"last statement labelled break",
			"\touter:\n\tfor range xs {\n\t\tdefer mark()\n\t\tbreak outer\n\t}\n",
			false,
		},
		{
			"return after continue targeting loop",
			"\tfor range xs {\n\t\tif ok {\n\t\t\tcontinue\n\t\t}\n\t\tdefer mark()\n\t\treturn\n\t}\n",
			true,
		},
		{
			"nested loop inner break outer repeats",
			"\tfor range xs {\n\t\tfor range ys {\n\t\t\tdefer mark()\n\t\t\tbreak\n\t\t}\n\t}\n",
			true,
		},
		{
			"nested loops labelled continue to outer",
			"\touter:\n\tfor range xs {\n\t\tfor range ys {\n\t\t\tdefer mark()\n\t\t\tcontinue outer\n\t\t}\n\t}\n",
			true,
		},
		{
			"nested loops labelled break to outer",
			"\touter:\n\tfor range xs {\n\t\tfor range ys {\n\t\t\tdefer mark()\n\t\t\tbreak outer\n\t\t}\n\t}\n",
			false,
		},
		{
			"nested loops labelled continue outer before return",
			"\touter:\n\tfor range xs {\n\t\tfor range ys {\n\t\t\tdefer mark()\n\t\t\tif ok {\n\t\t\t\tcontinue outer\n\t\t\t}\n\t\t\treturn\n\t\t}\n\t}\n",
			true,
		},
		{
			"break inside switch as last statement",
			"\tfor range xs {\n\t\tdefer mark()\n\t\tswitch {\n\t\tcase ok:\n\t\t\tbreak\n\t\t}\n\t}\n",
			true,
		},
		{
			"defer in switch case ending with break",
			"\tfor range xs {\n\t\tswitch {\n\t\tcase ok:\n\t\t\tdefer mark()\n\t\t\tbreak\n\t\t}\n\t}\n",
			true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			facts := collect(t, head+testCase.body+"}\n")
			index := slices.IndexFunc(facts.Calls, func(call syntax.Call) bool {
				return call.Name == "mark"
			})
			if index < 0 {
				t.Fatalf("no mark call in %+v", facts.Calls)
			}
			if got := facts.Calls[index].DeferredInLoop; got != testCase.want {
				t.Fatalf("DeferredInLoop = %v, want %v", got, testCase.want)
			}
		})
	}
}
