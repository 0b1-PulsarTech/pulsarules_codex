package complexity

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const (
	ID    = "complexity"
	needs = syntax.CapFunctions | syntax.CapParams
)

const (
	paramMaxComplexity = "max_complexity"
	paramMaxFuncLines  = "max_func_lines"
	paramMaxParams     = "max_params"
)

type Analyzer struct {
	schema       pass.Schema[thresholds]
	warnReporter finding.Reporter
}

const (
	defaultMaxComplexity = 15
	defaultMaxFuncLines  = 80
	defaultMaxParams     = 5
)

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:       schema(),
		warnReporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		return analyzer.resolveThresholds(ctx, fc.Path).checkFile(fc, file)
	})
}

func (analyzer *Analyzer) resolveThresholds(ctx *pass.Context, path string) thresholds {
	limits, _ := analyzer.schema.Decode(ctx.ParamsAt(ID, path))
	limits.warnReporter = analyzer.warnReporter
	return limits
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "code-smells",
		Summary:  "a function past the complexity, length or parameter limit",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs | syntax.CapParamFlags,
	}
}
