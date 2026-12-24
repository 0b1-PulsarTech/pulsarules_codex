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
				command.Opt("format"), command.Opt("print"), command.Opt("scope"),
				command.Opt("stage"), command.Opt("fail-on"),
				command.Opt("step"),
				command.Opt("skip"),
			},
		},
		{
			name:  "merge",
			build: mergeRunner,
			terms: []command.Term{
				command.Opt("into"), command.Opt("apply"), command.Opt("dry-run"),
				command.Opt("worktree"), command.Opt("keep-worktree"),
				command.Opt("print"), command.Opt("format"), command.Opt("scope"),
				command.Opt("fail-on"), command.Opt("step"), command.Opt("skip"),
				command.Lit("<branch>"),
			},
		},
	}
}
