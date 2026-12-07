package branchreads

import (
	"testing"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

func parse(t *testing.T, text string) *ast.Node {
	t.Helper()

	root := tsparse.Parse(text, core.ScriptKindTS).AsNode()
	return root.Statements()[0].Body()
}

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want bool
	}{
		{"if", "if (on) {}", true},
		{"negated if", "if (!on) {}", true},
		{"ternary", "const v = on ? 1 : 2;", true},
		{"switch", "switch (on) { case true: break; }", true},
		{"case clause", "switch (1) { case on: break; }", true},
		{"nested arrow", "const f = () => { if (on) {} };", true},
		{"member name only", "if (other.on) {}", false},
		{"stored", "this.value = on;", false},
		{"passed", "use(on);", false},
		{"while only", "while (on) {}", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body := parse(t, "function run(on: boolean) { "+testCase.body+" }")
			if got := Collect(body)["on"]; got != testCase.want {
				t.Fatalf("Collect(%q)[on] = %v, want %v", testCase.body, got, testCase.want)
			}
		})
	}
}
