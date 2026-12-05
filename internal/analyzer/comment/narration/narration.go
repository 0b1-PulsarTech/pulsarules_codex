package narration

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "history-narration"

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
			if !extFilter(fc) || language.ForExtension(fc.Extension).ID == "" {
				return nil
			}
			return scanFile(fc, analyzer.reporter, file.Comments)
		},
	)
}

func scanFile(
	fc pass.FileChange, reporter finding.Reporter, comments []syntax.Comment,
) []finding.Finding {
	var findings []finding.Finding
	phrases := narrationPhrases()
	spec := language.ForExtension(fc.Extension).Comments
	for _, block := range blocks(segmentsOf(comments, spec)) {
		for _, found := range findHits(wordsOf(block), phrases) {
			findings = append(findings, reporter.At(
				fc.Path,
				found.line,
				"comment narrates history: \""+found.phrase+"\"",
				"describe what the code does now; the change history belongs in the "+
					"commit message",
			))
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "comments",
		Summary:  "a comment that narrates history instead of describing the code",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapComments,
	}
}
