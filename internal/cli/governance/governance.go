package governance

import (
	"errors"
	"fmt"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

var errProjectDirRequired = errors.New(
	"governance requires --project DIR or PULSARULES_PROJECT_DIR",
)

type Command struct {
	project          string
	preset           string
	config           string
	scope            string
	rng              string
	format           string
	golangciConfig   string
	tuning           flags.Tuning
	allFiles         bool
	includeGenerated bool
	full             bool
	changedLines     bool
	requireTools     bool
	maxLocations     int
	baseline         baselineOpts
	env              flags.Environment
	command.Apply
}

func New(env flags.Environment) *Command {
	return &Command{env: env}
}

func (cmd *Command) ProjectDir() string {
	if cmd.project == "" {
		return cmd.env.ProjectDir
	}
	return cmd.project
}

type governanceRun struct {
	repo    *vcs.Repository
	cfg     *config.GovernanceConfig
	idx     *knowledge.Index
	catalog *emoji.Catalog
}

func (cmd *Command) loadGovernance(
	openRepository func() (*vcs.Repository, error),
	index *knowledge.Index,
	loadCatalog func() (*emoji.Catalog, error),
	newLayered func() *loader.Layered,
) (governanceRun, error) {
	repo, err := openRepository()
	if err != nil {
		return governanceRun{}, fmt.Errorf("open repository: %w", err)
	}
	cfg, err := cmd.governanceConfig(newLayered(), repo.Root())
	if err != nil {
		return governanceRun{}, err
	}

	catalog, err := loadCatalog()
	if err != nil {
		return governanceRun{}, fmt.Errorf("get emoji catalog: %w", err)
	}
	return governanceRun{repo: repo, cfg: cfg, idx: index, catalog: catalog}, nil
}

func (cmd *Command) Run(
	openRepository func() (*vcs.Repository, error),
	index *knowledge.Index,
	loadCatalog func() (*emoji.Catalog, error),
	newLayered func() *loader.Layered,
) error {
	if cmd.ProjectDir() == "" {
		return errProjectDirRequired
	}
	scope, err := parseScope(cmd.scope)
	if err != nil {
		return err
	}
	if err = cmd.checkBaseline(); err != nil {
		return err
	}
	if err = cmd.checkFormat(); err != nil {
		return err
	}

	run, err := cmd.loadGovernance(openRepository, index, loadCatalog, newLayered)
	if err != nil {
		return err
	}

	req, err := cmd.withLines(cmd.request(scope), run.repo)
	if err != nil {
		return err
	}
	sess := governance.NewSession(run.repo, run.idx, run.catalog, run.cfg).
		WithInstalledSkills(cmd.installedSkills(run.repo.Root()))
	report := sess.Analyze(req)
	if cmd.baseline.mode == baselineWrite {
		return cmd.writeBaseline(os.Stderr, run.repo.Root(), report)
	}
	report, err = cmd.useBaseline(os.Stderr, run.repo.Root(), report)
	if err != nil {
		return err
	}
	if cmd.format == formatSARIF {
		return cmd.finishSARIF(os.Stdout, os.Stderr, report)
	}
	return cmd.finish(os.Stderr, report)
}

func (cmd *Command) request(scope governance.Scope) governance.Request {
	files := governance.FileSetChanged
	if cmd.allFiles {
		files = governance.FileSetAll
	}
	return governance.Request{Scope: scope, Files: files, Range: cmd.rng}
}

func parseScope(raw string) (governance.Scope, error) {
	scope, err := governance.ParseScope(raw)
	if err != nil {
		return scope, fmt.Errorf("invalid --scope %w", err)
	}
	return scope, nil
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
