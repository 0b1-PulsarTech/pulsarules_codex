package calls

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollectCalls_Compared(t *testing.T) {
	t.Parallel()

	const head = "package p\n\nimport \"context\"\n\nfunc run(ctx context.Context) {\n"
	testCases := []struct {
		name string
		body string
		want bool
	}{
		{"equality", "\t_ = ctx == context.Background()\n", true},
		{"inequality on the left", "\t_ = context.TODO() != ctx\n", true},
		{"parenthesised operand", "\t_ = ctx == (context.Background())\n", true},
		{"argument value", "\tuse(context.Background())\n", false},
		{"assigned value", "\tfresh := context.Background()\n\t_ = fresh\n", false},
		{"inside a conjunction", "\t_ = context.Background() == nil && ctx == nil\n", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			facts := collect(t, head+testCase.body+"}\n")
			idx := slices.IndexFunc(facts.Calls, func(call syntax.Call) bool {
				return call.Name == "Background" || call.Name == "TODO"
			})
			if idx < 0 {
				t.Fatalf("no root call in %+v", facts.Calls)
			}
			if got := facts.Calls[idx].Compared; got != testCase.want {
				t.Fatalf("Compared = %v, want %v", got, testCase.want)
			}
		})
	}
}
