package twins

import (
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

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
			name:      "an optional member",
			statement: "a?.b(this.c)",
			want: "call:{a?.b(this.c)}(member:?.b{a?.b}(name:{a}), " +
				"member:c{this.c}(name:{this}))",
		},
		{
			name:      "optional call and element",
			statement: "a?.[0]?.()",
			want:      "call:?.{a?.[0]?.()}(index:?.{a?.[0]}(name:{a}, literal:{0}))",
		},
		{
			name:      "literals",
			statement: "f('a', `b`, 1, true, null)",
			want: "call:{f('a', `b`, 1, true, null)}(name:{f}, literal:{'a'}, literal:{`b`}, " +
				"literal:{1}, literal:{true}, literal:{null})",
		},
		{
			name:      "what no conditional can hold",
			statement: "f(...a, () => 1, function () {})",
			want: "call:{f(...a, () => 1, function () {})}(name:{f}, fixed:{...a}, " +
				"fixed:{() => 1}, fixed:{function () {}})",
		},
		{
			name:      "a conditional and operators",
			statement: "x = c ? !d : typeof e + 1",
			want:      "assign:={x = c ? !d : typeof e + 1}(name:{x}, choice:{c ? !d : typeof e + 1})",
		},
		{
			name:      "operators are wraps",
			statement: "x += -a || typeof b",
			want: "assign:+={x += -a || typeof b}(name:{x}, wrap:||{-a || typeof b}" +
				"(wrap:-{-a}(name:{a}), wrap:typeof{typeof b}(name:{b})))",
		},
		{
			name:      "a prefix step",
			statement: "++(n)",
			want:      "step:++{++(n)}(name:{n})",
		},
		{
			name:      "a construction is not read into",
			statement: "x = new A(b)",
			want:      "assign:={x = new A(b)}(name:{x}, other:{new A(b)})",
		},
		{
			name:      "a class takes its name from the assignment",
			statement: "x = class {}",
			want:      "assign:={x = class {}}(name:{x}, fixed:{class {}})",
		},
		{
			name:      "lines are joined",
			statement: "f(a,\n    b)",
			want:      "call:{f(a, b)}(name:{f}, name:{a}, name:{b})",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			text := "if (ok) { " + testCase.statement + "; } else { " + testCase.statement + "; }\n"
			got := ""
			if found := collected(t, core.ScriptKindTS, text); len(found) == 1 {
				got = syntaxtest.Part(found[0].Then[0])
			}
			if got != testCase.want {
				t.Errorf("Twins = %s, want %s", got, testCase.want)
			}
		})
	}
}

func TestCollect_Casts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want string
	}{
		{
			name: "a jsdoc cast is not read into",
			text: "if (ok) { box.item = /** @type {string} */ (value); } else { box.item = 1; }\n",
			want: "assign:={box.item = /** @type {string} */ (value)}" +
				"(member:item{box.item}(name:{box}), fixed:{/** @type {string} */ (value)})",
		},
		{
			name: "plain parentheses are dropped",
			text: "if (ok) { box.item = (value); } else { box.item = 1; }\n",
			want: "assign:={box.item = (value)}(member:item{box.item}(name:{box}), name:{value})",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := ""
			if found := collected(t, core.ScriptKindJS, testCase.text); len(found) == 1 {
				got = syntaxtest.Part(found[0].Then[0])
			}
			if got != testCase.want {
				t.Errorf("Twins = %s, want %s", got, testCase.want)
			}
		})
	}
}
