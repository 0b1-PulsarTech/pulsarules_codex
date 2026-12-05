package controlflow

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const (
	ID              = "control-flow"
	paramForbidElse = "forbid_else"
)

type Analyzer struct {
	maxNesting   int
	reporter     finding.Reporter
	elseReporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	const defaultMaxNesting = 4
	return &Analyzer{
		maxNesting:   defaultMaxNesting,
		reporter:     finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		elseReporter: finding.NewReporter(ID+"/else", finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	forbid := cfg.isElseForbidden
	return ctx.EachUnit(
		syntax.CapBlocks,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if forbid {
				findings := analyzer.checkBlocks(fc, file, nil, analyzer.reporter)
				return append(findings, forbidSyntaxElses(fc, file, analyzer.elseReporter)...)
			}
			inline := bodyExitElses(fc, file, analyzer.elseReporter)
			findings := analyzer.checkBlocks(fc, file, inline, analyzer.reporter)
			return append(findings, exitSyntaxElses(fc, file, analyzer.elseReporter)...)
		},
	)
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
		))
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
		Summary:  "a block nested past the depth limit, or an else after an exit",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapBlocks,
	}
}
