package facts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestFunctionFlags(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.Param
	}{
		{
			name: "boolean annotated parameters, optional and defaulted included",
			text: "function run(a: boolean, b?: boolean,\n  c: number, d: boolean = false) {}\n",
			want: []syntax.Param{
				{Name: "a", Line: 1},
				{Name: "b", Line: 1, Pos: 1},
				{Name: "d", Line: 2, Pos: 3},
			},
		},
		{
			name: "arrow and method parameters",
			text: "const f = (on: boolean) => {};\nclass A {\n  m(off: boolean) {}\n}\n",
			want: []syntax.Param{{Name: "on", Line: 1}, {Name: "off", Line: 3}},
		},
		{
			name: "union, destructured and untyped parameters are not flags",
			text: "function run(a: boolean | null, { b }: { b: boolean }, c, d: Boolean) {}\n",
		},
		{name: "a function without parameters", text: "function run() {}\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []syntax.Param
			for _, fn := range functionsOf(t, testCase.text, Options{}).out {
				got = append(got, fn.Flags...)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("flags %+v, want %+v", got, testCase.want)
			}
		})
	}
}
