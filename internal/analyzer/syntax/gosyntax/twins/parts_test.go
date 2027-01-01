package twins

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/syntaxtest"
)

func TestCollect_Parts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		statement string
		want      string
	}{
		{
			name:      "an assignment of a literal to a member",
			statement: `a.b = "x"`,
			want:      `assign:={a.b = "x"}(member:b{a.b}(name:{a}), literal:string{"x"})`,
		},
		{
			name:      "an operator assignment to an index",
			statement: `m[k] += -n`,
			want:      `assign:+={m[k] += -n}(index:{m[k]}(name:{m}, name:{k}), wrap:-{-n}(name:{n}))`,
		},
		{
			name:      "the predeclared values are literals",
			statement: `ok = true`,
			want:      `assign:={ok = true}(name:{ok}, literal:{true})`,
		},
		{
			name:      "a step",
			statement: `(n)++`,
			want:      `step:++{(n)++}(name:{n})`,
		},
		{
			name:      "a send",
			statement: `ch <- a + 1`,
			want: `send:{ch <- a + 1}(name:{ch}, ` +
				`wrap:+{a + 1}(name:{a}, literal:int{1}))`,
		},
		{
			name:      "a call with a function and a dereference",
			statement: "f(func() {\n\t\t\tg()\n\t\t}, *p)",
			want: "call:{f(func() {\n\tg()\n}, *p)}(name:{f}, fixed:{func() {\n\tg()\n}}, " +
				"wrap:*{*p}(name:{p}))",
		},
		{
			name:      "a spread argument",
			statement: `f(a...)`,
			want:      `call:...{f(a...)}(name:{f}, name:{a})`,
		},
		{
			name:      "a composite literal",
			statement: `v = T{}`,
			want:      `assign:={v = T{}}(name:{v}, other:{T{}})`,
		},
		{
			name:      "space inside a string stays",
			statement: `s = "a  b"`,
			want:      `assign:={s = "a  b"}(name:{s}, literal:string{"a  b"})`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body := "func run() {\n\tif ok {\n\t\t" + testCase.statement +
				"\n\t} else {\n\t\t" + testCase.statement + "\n\t}\n}\n"
			got := ""
			if found := collected(t, body); len(found) == 1 {
				got = syntaxtest.Part(found[0].Then[0])
			}
			if got != testCase.want {
				t.Errorf("Twins = %s, want %s", got, testCase.want)
			}
		})
	}
}
