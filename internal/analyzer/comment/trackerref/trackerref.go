package trackerref

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const ID = "tracker-reference"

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
	find := newFinder(cfg.standards)
	return ctx.EachUnit(
		syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if !extFilter(fc) || fc.Generated {
				return nil
			}
			return analyzer.scan(fc, find, file.Comments)
		},
	)
}

func (analyzer *Analyzer) scan(
	fc pass.FileChange, find finder, comments []syntax.Comment,
) []finding.Finding {
	var findings []finding.Finding
	spec := language.ForExtension(fc.Extension).Comments
	for _, comment := range comments {
		row := 0
		for text := range strings.SplitSeq(comment.Text, "\n") {
			if ref, found := find.find(lexer.CommentBody(text, spec)); found {
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					comment.Line+row,
					fmt.Sprintf("comment cites %q from a tracker", ref),
					"write the reason in words; the card or pull request goes in the commit message",
				))
			}
			row++
		}
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "comments",
		Summary:  "a comment that cites a card, an issue or a pull request",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapComments,
	}
}
