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
			name:      "a method call with a keyword argument",
			statement: "a.b(x, k=1)",
			want: "call:{a.b(x, k=1)}(member:b{a.b}(name:{a}), name:{x}, " +
				"wrap:k={k=1}(literal:{1}))",
		},
		{
			name:      "a subscript assignment",
			statement: `row["a"] = 1`,
			want: `assign:={row["a"] = 1}(index:{row["a"]}(name:{row}, literal:{"a"}), ` +
				`literal:{1})`,
		},
		{
			name:      "literals",
			statement: "f(1.5, True, False, None)",
			want: "call:{f(1.5, True, False, None)}(name:{f}, literal:{1.5}, literal:{True}, " +
				"literal:{False}, literal:{None})",
		},
		{
			name:      "what no conditional can hold",
			statement: "f(*a, **b, lambda: 1)",
			want: "call:{f(*a, **b, lambda: 1)}(name:{f}, fixed:{*a}, fixed:{**b}, " +
				"fixed:{lambda: 1})",
		},
		{
			name:      "a conditional and a walrus",
			statement: "f((n := 1), a if c else b)",
			want: "call:{f((n := 1), a if c else b)}(name:{f}, assign:{n := 1}" +
				"(name:{n}, literal:{1}), choice:{a if c else b})",
		},
		{
			name:      "operators are wraps",
			statement: "x += a + b or c",
			want: "assign:+={x += a + b or c}(name:{x}, wrap:or{a + b or c}" +
				"(wrap:+{a + b}(name:{a}, name:{b}), name:{c}))",
		},
		{
			name:      "an annotated assignment is not read into",
			statement: "x: int = 1",
			want:      "",
		},
		{
			name:      "a chained assignment is not read into",
			statement: "a = b = 1",
			want:      "",
		},
		{
			name:      "a tuple is not one value",
			statement: "x = 1, 2",
			want:      "assign:={x = 1, 2}(name:{x}, fixed:{1, 2})",
		},
		{
			name:      "an awaited call with a generator",
			statement: "await f(v for v in w)",
			want: "wrap:await{await f(v for v in w)}(call:{f(v for v in w)}" +
				"(name:{f}, other:{(v for v in w)}))",
		},
		{
			name:      "lines are joined",
			statement: "f(a,\n      b)",
			want:      "call:{f(a, b)}(name:{f}, name:{a}, name:{b})",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			text := "if ok:\n    " + testCase.statement + "\nelse:\n    " + testCase.statement + "\n"
			got := ""
			if found := collected(t, text); len(found) == 1 {
				got = syntaxtest.Part(found[0].Then[0])
			}
			if got != testCase.want {
				t.Errorf("Twins = %s, want %s", got, testCase.want)
			}
		})
	}
}
