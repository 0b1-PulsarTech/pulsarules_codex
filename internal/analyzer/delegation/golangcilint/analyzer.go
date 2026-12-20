package golangcilint

import (
	"os/exec"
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
	if analyzer.path == "" || !ctx.Applies(Languages()...) {
		return nil
	}
	// A missing binary is an environment fact, not a finding; it is reported as not run.
	if _, err := exec.LookPath(analyzer.path); err != nil {
		ctx.NotRun.Report(ID, "binary not found")
		return nil
	}
	return analyzer.runLint(ctx.ProjectDir, extractGolangciConfigPath(ctx), ctx.Modules.Selected)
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
