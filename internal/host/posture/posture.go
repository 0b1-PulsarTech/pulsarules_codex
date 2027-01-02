package posture

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"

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
	// entry is the instructions line as the config spells it.
	entry string
}

func Plan(homes Homes, text string, intent Intent) []Step {
	read := reader{text: text, home: homes.User, pending: map[string]bool{}}
	var codex []Step
	// Planned first: it writes into a file of the user's, which another agent may read too.
	if homes.Codex != "" {
		step := read.codex(homes.Codex, intent)
		if step.Action == ActionWrite {
			read.pending[ownedfile.FollowLinks(step.Path)] = true
		}
		codex = []Step{step}
	}
	var claude, opencode, antigravity []Step
	if homes.Claude != "" {
		claude = []Step{read.claude(homes.Claude, intent)}
	}
	if homes.Opencode != "" {
		opencode = read.opencode(homes, intent)
	}
	if homes.Gemini != "" {
		antigravity = []Step{read.antigravity(homes.Gemini, intent)}
	}
	return slices.Concat(claude, opencode, codex, antigravity)
}

func Apply(steps []Step, text string) (applied int, ledger ownedfile.Ledger, err error) {
	failed := map[string]bool{}
	for _, step := range steps {
		// A later step of the same agent builds on the one that failed.
		if step.Action != ActionWrite && step.Action != ActionRemove || failed[step.Host] {
			continue
		}
		var stepErr error
		switch {
		case step.Host == HostCodex:
			stepErr = applyCodex(step, text, &ledger)
		case filepath.Base(step.Path) == ownName:
			stepErr = applyOwn(step, text, &ledger)
		default:
			stepErr = applyConfig(step)
		}
		if stepErr != nil {
			failed[step.Host] = true
			err = errors.Join(err,
				fmt.Errorf("%s posture for %s: %w", step.Action, step.Host, stepErr))
			continue
		}
		applied++
	}
	return applied, ledger, err
}
