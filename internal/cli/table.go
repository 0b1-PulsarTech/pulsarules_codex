package cli

import (
	"io"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/list"
)

type entry struct {
	name  string
	build func(env flags.Environment) runner
	terms []command.Term
	// A nil bootstrapFailed reports the error and exits 1.
	bootstrapFailed func(out io.Writer, err error) int
}

func table() []entry {
	return slices.Concat(renderEntries(), installEntries(), checkEntries(), toolEntries())
}

func renderEntries() []entry {
	return []entry{
		{
			name:  "generate",
			build: generateRunner,
			terms: []command.Term{command.Opt("root"), command.Opt("out")},
		},
		{
			name:  "validate",
			build: validateRunner,
			terms: []command.Term{
				command.Opt("root"),
				command.Opt("overlay"),
				command.Opt("update-manifest"),
			},
		},
		{
			name:  "list",
			build: listRunner,
			terms: []command.Term{
				command.Opt("root"),
				command.Opt("format"),
				command.Opt("unenforced"),
				command.Lit(list.Synopsis()),
			},
		},
	}
}

func installEntries() []entry {
	return []entry{
		{
			name:  "install",
			build: installRunner,
			terms: []command.Term{
				command.Opt("root"),
				command.Req("global", "project"),
				command.Opt("target"),
				command.Req("all", "skills", "router-only"),
				command.Opt("no-hooks"), command.Opt("no-mcp"),
				command.Opt("subagents"),
				command.Opt("no-subagents"),
				command.Opt("ignore-in"),
				command.Opt("print-hooks"),
				command.Opt("hooks-scope"),
				command.Opt("layout"),
				command.Opt("overlay"),
				command.Opt("interactive"),
				command.Opt("git-hooks"),
				command.Opt("no-git-hooks"),
				command.Opt("languages"),
				command.Opt("components"),
				command.Opt("typographic-severity"),
				command.Opt("branch-extra-types"),
				command.Opt("coordinator-dir"), command.Opt("coordinator-tracker"),
			},
		},
		{
			name:  "uninstall",
			build: uninstallRunner,
			terms: []command.Term{
				command.Req("global", "project"),
				command.Opt("target"),
				command.Opt("hooks-scope"),
				command.Opt("keep-skills"),
			},
		},
		{
			name:  "prune-user-mcp",
			build: pruneUserMCPRunner,
			terms: []command.Term{
				command.Opt("apply"), command.Opt("dry-run"), command.Opt("keep"),
			},
		},
		{
			name:  "package",
			build: packageRunner,
			terms: []command.Term{command.Opt("root"), command.Opt("out")},
		},
	}
}

func checkEntries() []entry {
	return []entry{
		{
			name:  "commitlint",
			build: commitlintRunner,
			terms: []command.Term{command.Opt("msg", "file"), command.Opt("project")},
		},
		{
			name:  "governance",
			build: governanceRunner,
			terms: []command.Term{
				command.Opt("project"),
				command.Opt("root"),
				command.Opt("preset"),
				command.Opt("scope"),
				command.Opt("range"), command.Opt("module"),
				command.Opt("config"),
				command.Opt("golangci-config"),
				command.Opt("all-files"), command.Opt("include-generated"),
				command.Opt("full"), command.Opt("reminders"), command.Opt("changed-lines"),
				command.Opt("base"), command.Opt("new-findings"), command.Opt("pre-push"),
				command.Opt("require-tools"), command.Opt("max-locations"),
				command.Opt("format"), command.Opt("baseline"),
				command.Opt("baseline-file"), command.Opt("include-new"),
				command.Opt("apply"), command.Opt("dry-run"),
				command.Opt("typographic-severity"), command.Opt("branch-extra-types"),
			},
		},
		{
			name:  "clean",
			build: cleanRunner,
			terms: []command.Term{
				command.Opt("project"), command.Opt("apply", "write"), command.Opt("dry-run"),
			},
		},
		{
			name:  "trust",
			build: trustRunner,
			terms: []command.Term{
				command.Opt("project"), command.Opt("config"), command.Opt("apply"),
				command.Opt("dry-run"),
			},
		},
		{
			name:  "facts",
			build: factsRunner,
			terms: []command.Term{command.Opt("project")},
		},
		{
			name:  "corrections",
			build: correctionsRunner,
			terms: []command.Term{
				command.Opt("project"), command.Opt("since"), command.Opt("format"),
				command.Opt("min-count"), command.Opt("threshold"), command.Opt("no-excerpts"),
			},
		},
		{
			name:  "evals",
			build: evalsRunner,
			terms: []command.Term{command.Req("artifact"), command.Opt("scenario")},
		},
		{
			name:  "hook-events",
			build: hookEventsRunner,
			terms: []command.Term{command.Opt("session"), command.Opt("summary")},
		},
		{
			name:            "hook",
			build:           hookRunner,
			terms:           []command.Term{command.Lit("<mode>")},
			bootstrapFailed: hook.BootstrapFailed,
		},
	}
}
