package posturerows

import (
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
)

type input struct {
	trigger.Payload
	agent string
}

func TestRows_PostureOnlyForAgentsThatSkipTheGlobalFile(t *testing.T) {
	t.Parallel()

	const text = "Measure first.\n"
	testCases := []struct {
		name     string
		agent    string
		isClaude bool
		want     int
	}{
		{name: "explore", agent: "Explore", isClaude: true, want: 1},
		{name: "plan", agent: "Plan", isClaude: true, want: 1},
		{name: "general purpose", agent: "general-purpose", isClaude: true},
		{name: "an agent of the project", agent: "reviewer", isClaude: true},
		{name: "no agent type", isClaude: true},
		{name: "another host", agent: "Explore"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			rows := Rows(Spec[input]{
				Templates: fstest.MapFS{"hooks/posture.txt": {Data: []byte(text)}},
				IsClaude:  testCase.isClaude,
				AgentType: func(in input) string { return in.agent },
			})
			got := 0
			for _, row := range rows {
				in := input{agent: testCase.agent}
				if row.Event != "SubagentStart" || !row.Match(in) {
					continue
				}
				got++
				for range 2 {
					emission, err := row.Produce(in)
					if err != nil || emission != (trigger.Emission{Text: text}) {
						t.Errorf("Produce = %+v, %v, want the text on every call", emission, err)
					}
				}
			}
			if got != testCase.want {
				t.Errorf("rows = %d, want %d", got, testCase.want)
			}
		})
	}
}
