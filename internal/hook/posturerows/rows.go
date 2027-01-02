package posturerows

import (
	"fmt"
	"io/fs"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/trigger"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/contract"
)

type Spec[Input trigger.Payload] struct {
	Templates fs.FS
	IsClaude  bool
	AgentType func(Input) string
}

func Rows[Input trigger.Payload](spec Spec[Input]) []trigger.Row[Input] {
	return []trigger.Row[Input]{{
		ID: "subagent-posture", Event: "SubagentStart", Mode: "subagent-start",
		// Claude Code starts these two agents without the global rules every other one reads.
		Match: func(in Input) bool {
			kind := spec.AgentType(in)
			return spec.IsClaude && (kind == "Explore" || kind == "Plan")
		},
		Produce: func(Input) (trigger.Emission, error) {
			text, err := contract.Posture(spec.Templates)
			if err != nil {
				return trigger.Emission{}, fmt.Errorf("subagent posture: %w", err)
			}
			return trigger.Emission{Text: text}, nil
		},
	}}
}
