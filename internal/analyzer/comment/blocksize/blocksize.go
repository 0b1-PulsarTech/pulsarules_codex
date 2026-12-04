package blocksize

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "big-comment"

const paramMaxLines = "max_lines"

type Analyzer struct {
	maxLines int
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	const defaultMaxCommentLines = 3
	return &Analyzer{
		// A kept comment justifies itself in one sentence: three lines fits it, wrapped;
		// a fourth is the first line of a paragraph.
		maxLines: defaultMaxCommentLines,
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	ml := analyzer.resolveMaxLines(ctx)
	extFilter := pass.ExtensionFilter(ctx, ID, language.SourceExtensions())
	bound := limit{maxLines: ml, reporter: analyzer.reporter}
	return ctx.EachUnit(
		syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if !extFilter(fc) || language.ForExtension(fc.Extension).ID == "" {
				return nil
			}
			return scanFile(fc, file.Comments, bound)
		},
	)
}

func (analyzer *Analyzer) resolveMaxLines(ctx *pass.Context) int {
	return ctx.Params(ID).Int(paramMaxLines, analyzer.maxLines)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:     ID,
		Rule:   "comments",
		Needs:  syntax.CapComments,
		Params: []string{paramMaxLines, pass.ParamExtensions},
	}
}
