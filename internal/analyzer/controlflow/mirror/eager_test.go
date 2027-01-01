package mirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestAdvise_EagerForms(t *testing.T) {
	t.Parallel()

	maps := map[string]string{"m": "map[string]int", "k": "string", "j": "string"}
	testCases := []goCase{
		{
			name:  "a channel whose owner the if also reaches",
			then:  send(member(member(name("n"), "last"), "link"), number("1")),
			other: send(member(name("n"), "ch"), number("1")),
			want: "start with target := n.ch, a name new to the function, set target = n.last.link inside the if, " +
				"and send to target once",
		},
		{
			name:  "a channel the condition protects",
			then:  send(member(name("p"), "first"), number("1")),
			other: send(member(member(name("p"), "last"), "link"), number("1")),
		},
		{
			name:  "a channel from a call",
			then:  send(call(name("open")), number("1")),
			other: send(call(name("shut")), number("1")),
		},
		{
			name:  "two variable keys",
			then:  step(index(name("m"), name("k"))),
			other: step(index(name("m"), name("j"))),
			types: maps, leave: syntax.ExitLoop, want: exitContinue,
		},
		{
			name:  "a key that is a call",
			then:  step(index(name("m"), call(name("key")))),
			other: step(index(name("m"), name("j"))),
			types: maps, leave: syntax.ExitLoop,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := goSuggestion(testCase); got != testCase.want {
				t.Errorf("Advise suggestion = %q, want %q", got, testCase.want)
			}
		})
	}
}
