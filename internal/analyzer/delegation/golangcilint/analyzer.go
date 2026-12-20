package golangcilint

import (
	"os"
	"os/exec"
	"strings"
	"time"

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
	path    string
	runner  string
	timeout time.Duration
	pause   func(time.Duration)
	failure finding.Reporter
	warning finding.Reporter
}

func NewAnalyzer(golangciLintPath string) *Analyzer {
	const golangciLintTimeout = 2 * time.Minute
	return &Analyzer{
		path: golangciLintPath,
		// Per call, not aggregated over runPerModule's loop: modules vary in size,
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
	path, runner := analyzer.selectRunner(cfg.linter)
	if path == "" {
		return nil
	}
	// A missing binary is an environment fact, not a finding; it is reported as not run.
	if _, err := exec.LookPath(path); err != nil {
		ctx.NotRun.Report(ID, "binary not found")
		return nil
	}
	delegate := *analyzer
	delegate.path = path
	delegate.runner = runner
	return delegate.runLint(ctx.ProjectDir, cfg.configPath, ctx.Modules.Selected)
}

func (analyzer *Analyzer) selectRunner(preference string) (path string, runner string) {
	if preference == "golangci" {
		return analyzer.path, "golangci"
	}
	vxc := strings.TrimSpace(os.Getenv("PULSARULES_VXC"))
	if vxc == "" {
		vxc = "vxc"
	}
	if preference != "golangci" {
		if foundPath, err := exec.LookPath(vxc); err == nil {
			return foundPath, "vxc"
		}
	}
	if analyzer.path == "" {
		return "", ""
	}
	return analyzer.path, "golangci"
}

func extractGolangciConfigPath(ctx *pass.Context) string {
	// Through ctx.Params, not ctx.Config, which dereferences a nil Config.
	cfg, _ := schema().Decode(ctx.Params(ID))
	return cfg.configPath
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
	linter     string
}

const ParamLinter = "linter"

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Text(
			ParamConfigPath, "golangci-lint config file; empty lets the tool find its own", "",
			func(cfg *settings, value string) { cfg.configPath = value },
		),
		pass.Text(
			ParamLinter, "linter runner: auto, vxc, or golangci-lint", "auto",
			func(cfg *settings, value string) { cfg.linter = value },
		),
	).Across(func(cfg settings) string {
		switch cfg.linter {
		case "auto", "vxc", "golangci":
			return ""
		default:
			return ParamLinter + ": want auto, vxc, or golangci"
		}
	})
}
