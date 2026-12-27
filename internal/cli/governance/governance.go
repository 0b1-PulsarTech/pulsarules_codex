package governance

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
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
	modules          moduleFlags
	tuning           flags.Tuning
	allFiles         bool
	includeGenerated bool
	full             bool
	changedLines     bool
	newFindings      bool
	reminders        bool
	base             string
	requireTools     bool
	maxLocations     int
	baseline         baselineOpts
	prePush          string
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
	modules, err := cmd.selectedModules(run.repo.Root())
	if err != nil {
		return err
	}

	if err = errors.Join(cmd.checkBase(scope), cmd.checkPrePush(scope)); err != nil {
		return err
	}
	if cmd.prePush != "" {
		return cmd.judgePush(os.Stdin, run, modules)
	}
	req, base, err := cmd.withChanges(cmd.request(scope), run.repo)
	if err != nil {
		return err
	}
	writeBase(os.Stderr, base)
	req.Modules = modules
	run.since = base.Commit
	return cmd.judge(run, run.repo, req)
}

func (cmd *Command) judge(
	run governanceRun, repo governance.Repository, req governance.Request,
) error {
	analyze := func(judged governance.Repository, asked governance.Request) findings.Report {
		return governance.NewSession(judged, run.idx, run.catalog, run.cfg).
			WithInstalledSkills(cmd.installedSkills(run.repo.Root())).
			WithLinter(cmd.env.Linter).
			WithSummaries(summarycache.Open(cmd.env.SummaryLimit, slog.Default())).
			Analyze(asked)
	}
	req.Reminders = cmd.listsReminders(run.cfg.Preset, req.Scope)
	report, reminders := analyze(repo, req).WithoutReminders()
	if cmd.baseline.mode == baselineWrite {
		return cmd.writeBaseline(os.Stderr, run.repo.Root(), report)
	}
	report, err := cmd.sinceMergeBase(run, req, report, analyze)
	if err != nil {
		return err
	}
	report, err = cmd.settle(os.Stderr, run.repo.Root(), report)
	if err != nil {
		return err
	}
	report = report.WithReminders(reminders)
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
