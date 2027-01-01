package cli

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"

func measureEntries() []entry {
	return []entry{
		{
			name:  "spend",
			build: spendRunner,
			terms: []command.Term{
				command.Opt("project"), command.Opt("since"), command.Opt("by"),
				command.Opt("top"), command.Opt("format"), command.Opt("cost"),
				command.Opt("compliance"), command.Opt("all-projects"),
				command.Opt("cache"), command.Opt("host"),
			},
		},
		{
			name:  "tools",
			build: toolsRunner,
			terms: []command.Term{
				command.Opt("project"), command.Opt("since"), command.Lit("report"),
			},
		},
	}
}
