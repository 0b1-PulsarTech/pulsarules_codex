package governance

import (
	"errors"
	"flag"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
)

func (cmd *Command) Bind(fs *flag.FlagSet) {
	const defaultMaxLocations = 5

	fs.StringVar(&cmd.project, "project", "", "project `DIR` to analyze")
	cmd.bindModules(fs)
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
		"keep only findings on lines changed against HEAD, or against the branch base with "+
			"--scope changed (file-level findings stay)",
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

func (cmd *Command) projectConfig(
	layered *loader.Layered,
	root string,
) (*config.GovernanceConfig, error) {
	// ApplyPreset silently ignores an unknown name, so reject it here.
	if cmd.preset != "" && !config.ValidPreset(cmd.preset) {
		return nil, errors.New(config.UnknownPreset("invalid --preset", cmd.preset))
	}
	file, err := layered.Load(root, cmd.config, cmd.preset)
	if err != nil {
		return nil, err
	}
	return loader.Build(file, cmd.preset)
}

func (cmd *Command) governanceConfig(
	layered *loader.Layered,
	root string,
) (*config.GovernanceConfig, error) {
	cfg, err := cmd.projectConfig(layered, root)
	if err != nil {
		return nil, err
	}
	if cmd.includeGenerated {
		cfg.IncludeGenerated = true
	}
	if cmd.golangciConfig != "" {
		cfg.SetParam(golangcilint.ID, golangcilint.ParamConfigPath, cmd.golangciConfig)
	}
	if err = cmd.tuning.Validate(); err != nil {
		return nil, err
	}
	cmd.tuning.Apply(cfg)
	return cfg, nil
}
