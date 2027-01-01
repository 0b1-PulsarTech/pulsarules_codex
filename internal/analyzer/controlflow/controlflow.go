package controlflow

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const (
	ID                   = "control-flow"
	paramForbidElse      = "forbid_else"
	paramMinIfComplexity = "min_if_complexity"
	// golangci-lint's //nolint:nestif also silences the nested-if finding it covers.
	NestifAlias = "nestif"
)

type Analyzer struct {
	maxNesting     int
	reporter       finding.Reporter
	elseReporter   finding.Reporter
	nestedReporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	const defaultMaxNesting = 4
	return &Analyzer{
		maxNesting:   defaultMaxNesting,
		reporter:     finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		elseReporter: finding.NewReporter(ID+"/else", finding.SeverityWarning, finding.CatAST),
		nestedReporter: finding.NewReporter(
			ID+"/nested-if", finding.SeverityWarning, finding.CatAST,
		),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(
		syntax.CapBlocks,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
			nested := checkNestedIfs(fc, file, cfg.minIfComplexity, analyzer.nestedReporter)
			return append(analyzer.checkElsesAndDepth(ctx, fc, file, cfg), nested...)
		},
	)
}

func (analyzer *Analyzer) checkElsesAndDepth(
	ctx *pass.Context,
	fc pass.FileChange,
	file *syntax.File,
	cfg settings,
) []finding.Finding {
	if cfg.isElseForbidden {
		findings := analyzer.checkBlocks(fc, file, nil, analyzer.reporter)
		forbidden := forbidSyntaxElses(fc, file, analyzer.elseReporter, ForbidsElse(ctx, fc.Path))
		return append(findings, forbidden...)
	}
	inline := bodyExitElses(fc, file, analyzer.elseReporter)
	findings := analyzer.checkBlocks(fc, file, inline, analyzer.reporter)
	return append(findings, exitSyntaxElses(fc, file, analyzer.elseReporter)...)
}

func (analyzer *Analyzer) checkBlocks(
	fc pass.FileChange,
	file *syntax.File,
	inline []placedFinding,
	reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	for _, block := range file.Blocks {
		// An else finding sits just before the block its else opens.
		for len(inline) > 0 && inline[0].line <= block.Line {
			findings = append(findings, inline[0].hit)
			inline = inline[1:]
		}
		if block.Depth <= analyzer.maxNesting {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			block.Line,
			fmt.Sprintf("nesting depth %d exceeds max %d", block.Depth, analyzer.maxNesting),
			"extract inner logic into helper functions",
		).Sized(finding.Size{
			Of: "nesting depth in " + file.Enclosing(block.Line), Value: block.Depth,
			IsAdvisory: true,
		}))
	}
	for _, rest := range inline {
		findings = append(findings, rest.hit)
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "code-smells",
		Summary:  "a block nested too deep, a heavy nest of ifs, or an else after an exit",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapBlocks,
	}
}
