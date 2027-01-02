package posture

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

type Homes struct{ User, Claude, Opencode, Codex, Gemini string }

type Action string

const (
	ActionWrite   Action = "write"
	ActionPresent Action = "present"
	ActionBlocked Action = "blocked"
	ActionRemove  Action = "remove"
	ActionNone    Action = "none"
)

type Intent string

const (
	IntentWrite  Intent = "write"
	IntentRemove Intent = "remove"
)

const (
	HostClaude      = "claude"
	HostOpencode    = "opencode"
	HostCodex       = "codex"
	HostAntigravity = "antigravity"
)

const ownName = "pulsarules-posture.md"

type Step struct {
	Host, Path, Detail string
	Action             Action
}

func Plan(homes Homes, text string, intent Intent) []Step {
	read := reader{text: text, home: homes.User, pending: map[string]bool{}}
	var steps []Step
	if homes.Claude != "" {
		steps = append(steps, read.claude(homes.Claude, intent))
	}
	if homes.Gemini != "" {
		steps = append(steps, read.antigravity(homes.Gemini, intent))
	}
	return steps
}

func Apply(steps []Step, text string) (applied int, ledger ownedfile.Ledger, err error) {
	for _, step := range steps {
		if step.Action != ActionWrite && step.Action != ActionRemove {
			continue
		}
		err = applyOwn(step, text, &ledger)
		if err != nil {
			return applied, ledger, fmt.Errorf("%s posture for %s: %w", step.Action, step.Host, err)
		}
		applied++
	}
	return applied, ledger, nil
}
