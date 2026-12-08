package governance

import (
	"flag"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
)

func (cmd *Command) Bind(fs *flag.FlagSet) {
	const defaultMaxLocations = 5

	fs.StringVar(&cmd.project, "project", "", "project `DIR` to analyze")
	fs.StringVar(
		&cmd.preset,
		"preset",
		"",
		"analyzer preset (`"+strings.Join(config.Presets(), "|")+
			"`); wins over the project config file",
	)
	fs.StringVar(
		&cmd.config,
		"config",
		"",
		"config file `PATH` replacing the user, project and private layers (default: all three)",
	)
	scopes := governance.ScopeNames()
	fs.StringVar(
		&cmd.scope,
		"scope",
		scopes[0],
		"analysis scope (`"+strings.Join(scopes, "|")+"`)",
	)
	fs.StringVar(
		&cmd.rng,
		"range",
		"",
		"revision `RANGE` the history scope and commit-size judge; with --scope history it also "+
			"limits file findings to the files A..B changed, even with --all-files "+
			"(files are read from the worktree, not from B) (default: staged change)",
	)
	cmd.bindFormat(fs)
	fs.StringVar(
		&cmd.golangciConfig,
		"golangci-config",
		"",
		".golangci.yml `PATH` (overrides auto-discovery)",
	)
	cmd.tuning.Bind(fs)
	cmd.bindBaseline(fs)
	fs.BoolVar(
		&cmd.allFiles,
		"all-files",
		false,
		"analyze every source file in the tree instead of only changed ones",
	)
	fs.BoolVar(
		&cmd.includeGenerated,
		"include-generated",
		false,
		"report findings in generated files too (suppressed by default)",
	)
	fs.BoolVar(
		&cmd.full,
		"full",
		false,
		"list every finding with its rule instead of the grouped summary",
	)
	fs.BoolVar(
		&cmd.changedLines,
		"changed-lines",
		false,
		"keep only findings on lines changed against HEAD (file-level findings stay)",
	)
	fs.BoolVar(
		&cmd.requireTools,
		"require-tools",
		false,
		"fail when a delegated tool is missing and its analyzer did not run (for CI)",
	)
	fs.IntVar(
		&cmd.maxLocations,
		"max-locations",
		defaultMaxLocations,
		"locations `N` listed per analyzer in the grouped summary",
	)
}
