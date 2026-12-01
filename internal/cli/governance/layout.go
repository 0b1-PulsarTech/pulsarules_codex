package governance

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"

func (cmd *Command) layout() findings.Layout {
	if cmd.full {
		return findings.CLI()
	}
	return findings.Compact(cmd.maxLocations)
}
