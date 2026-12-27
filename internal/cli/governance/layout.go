package governance

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func (cmd *Command) listsReminders(preset string, scope governance.Scope) bool {
	return cmd.reminders || preset == config.PresetStrict && cmd.prePush == "" &&
		scope != governance.ScopeCommit && scope != governance.ScopeHistory
}

func (cmd *Command) layout() findings.Layout {
	if cmd.full {
		return findings.CLI()
	}
	return findings.Compact(cmd.maxLocations)
}
