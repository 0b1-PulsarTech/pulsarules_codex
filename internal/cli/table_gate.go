package cli

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
)

func toolEntries() []entry {
	return slices.Concat(measureEntries(), gateEntries())
}

func gateEntries() []entry {
	return []entry{
		{
			name:  "gate",
			build: gateRunner,
			terms: []command.Term{
				command.Opt("project"), command.Opt("target"), command.Opt("range"),
				command.Opt("format"), command.Opt("fail-on"), command.Opt("step"),
				command.Opt("skip"),
			},
		},
	}
}
