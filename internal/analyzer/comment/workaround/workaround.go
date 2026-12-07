package workaround

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "workaround-comment"

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	extFilter := pass.ExtensionFilter(ctx, ID, cfg.extensions)
	return ctx.EachUnit(
		syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if !extFilter(fc) || fc.Generated || language.ForExtension(fc.Extension).ID == "" {
				return nil
			}
			return scanFile(fc, analyzer.reporter, cfg.phrases, file.Comments)
		},
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "comments",
		Summary:  "a comment that justifies a workaround instead of fixing its cause",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapComments,
	}
}
