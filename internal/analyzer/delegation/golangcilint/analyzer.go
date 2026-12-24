package golangcilint

import (
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/compile"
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
	if analyzer.selection.Extent != ExtentChangedPackages {
		targets := fullTargets(ctx.ProjectDir, ctx.Modules.Selected, ctx.Workspace)
		return analyzer.lintTargets(ctx, cfg, targets)
	}
	workspace := projectWorkspace(ctx.ProjectDir)
	workspace.ConfigPath, workspace.GoFlags = configFlag, compile.GoFlags(ctx.ProjectDir)
	selection := touched.Select(ctx, workspace)
	hits := analyzer.lintTargets(ctx, cfg, packageTargets(ctx.ProjectDir, selection))
	broken := compile.Run(ctx, ID+"/typecheck", selection.Builds)
	return append(hits, newErrors(hits, broken)...)
}

func newErrors(linted, broken []finding.Finding) []finding.Finding {
	type place struct {
		file string
		line int
	}
	known := map[place]bool{}
	for _, hit := range linted {
		if hit.IsBuildError {
			known[place{file: hit.File, line: hit.Line}] = true
		}
	}
	return slices.DeleteFunc(broken, func(hit finding.Finding) bool {
		return known[place{file: hit.File, line: hit.Line}]
	})
}

func (analyzer *Analyzer) lintTargets(
	ctx *pass.Context, cfg settings, targets []lintTarget,
) []finding.Finding {
	configFlag := ConfigPath(ctx.ProjectDir, cfg.configPath)
	lint, err := analyzer.selectRunner(cfg.linter, configFlag)
	if errors.Is(err, errNoLinter) {
		// A missing binary in auto mode is an environment fact, reported as not run.
		ctx.NotRun.Report(ID, "binary not found")
		if analyzer.selection.Extent == ExtentChangedPackages {
			ctx.Gaps.Report("the Go lint: no linter was found")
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

func projectWorkspace(projectDir string) touched.Workspace {
	workspace := touched.Workspace{Uses: parseGoWorkModules(projectDir)}
	if !hasGoWork(projectDir) {
		// Go then takes the go.work of a parent directory, or the one GOWORK names.
		workspace.Above = touched.ListedBy(projectDir, compile.GoWork(projectDir))
	}
	return workspace
}
