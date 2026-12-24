package golangcilint

import (
	"errors"
	"fmt"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/touched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/tools"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID              = "golangci-lint"
	ParamConfigPath = "config_path"
)

type Analyzer struct {
	path      string
	selection Selection
	lint      lintRunner
	timeout   time.Duration
	pause     func(time.Duration)
	failure   finding.Reporter
	warning   finding.Reporter
}

func NewAnalyzer(golangciLintPath string, selection Selection) *Analyzer {
	const golangciLintTimeout = 2 * time.Minute
	return &Analyzer{
		path:      golangciLintPath,
		selection: selection,
		lint:      golangciRunner{path: golangciLintPath},
		// Per call, not aggregated over the module loop: modules vary in size,
		// so sharing one budget would starve a large one.
		timeout: golangciLintTimeout,
		pause:   time.Sleep,
		failure: finding.NewReporter(ID, finding.SeverityError, finding.CatSyntax),
		warning: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if !ctx.Applies(Languages()...) {
		return nil
	}
	cfg, _ := schema().Decode(ctx.Params(ID))
	configFlag := ConfigPath(ctx.ProjectDir, cfg.configPath)
	isPackageRun := analyzer.selection.Extent == ExtentChangedPackages
	lint, err := analyzer.selectRunner(cfg.linter, configFlag)
	if errors.Is(err, errNoLinter) {
		// A missing binary in auto mode is an environment fact, reported as not run.
		ctx.NotRun.Report(ID, "binary not found")
		if isPackageRun {
			ctx.Gaps.Report("the Go lint and compile errors: no linter was found")
		}
		return nil
	}
	if err != nil {
		return []finding.Finding{analyzer.failure.New(err.Error())}
	}
	if lint == nil {
		return nil
	}
	delegate := *analyzer
	delegate.lint = lint
	targets := moduleTargets(ctx.ProjectDir, ctx.Modules.Selected)
	if isPackageRun {
		targets = packageTargets(ctx.ProjectDir, touched.Select(ctx, touched.Workspace{
			Uses: parseGoWorkModules(ctx.ProjectDir), ConfigPath: configFlag,
		}))
	}
	return delegate.runLint(ctx, cfg.configPath, targets)
}

func (analyzer *Analyzer) Command(projectDir string, params map[string]any) ([]string, error) {
	cfg, _ := schema().Decode(params)
	configFlag := ConfigPath(projectDir, cfg.configPath)
	lint, err := analyzer.selectRunner(cfg.linter, configFlag)
	if err != nil {
		return nil, err
	}
	if lint == nil {
		return nil, fmt.Errorf("choose a linter: %w", errNoLinter)
	}
	return append([]string{lint.binary()}, lint.gateArgs(configFlag)...), nil
}

func Tools() []tools.Tool {
	return []tools.Tool{{Name: ID, Analyzer: ID, Languages: Languages()}}
}

func Languages() []language.ID {
	return []language.ID{language.Go}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "code-smells",
		Languages: Languages(),
		Summary:   "a finding reported by golangci-lint",
		Severity:  "error",
		Schema:    schema(),
	}
}

type settings struct {
	configPath string
	linter     Runner
}

const ParamLinter = "linter"

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Text(
			ParamConfigPath, "golangci-lint config file; empty lets the tool find its own", "",
			func(cfg *settings, value string) { cfg.configPath = value },
		),
		pass.Text(
			ParamLinter, "linter runner: auto, vxc, or golangci", string(RunnerAuto),
			func(cfg *settings, value string) { cfg.linter = Runner(value) },
		),
	).Across(func(cfg settings) string {
		if _, known := ParseRunner(string(cfg.linter)); known {
			return ""
		}
		return ParamLinter + ": want auto, vxc, or golangci"
	})
}
