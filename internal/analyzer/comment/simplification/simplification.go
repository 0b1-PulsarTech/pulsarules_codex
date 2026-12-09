package simplification

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const ID = "simplification-path"

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema: schema(),
		reporter: finding.NewReporter(
			ID, finding.SeverityWarning, finding.CatSyntax,
		),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	extFilter := pass.ExtensionFilter(ctx, ID, cfg.extensions)
	return ctx.EachUnit(
		syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			lang := language.ForExtension(fc.Extension)
			if !extFilter(fc) || lang.ID == "" {
				return nil
			}
			return scanFile(file.Comments, fc.Path, lang, analyzer.reporter)
		},
	)
}

func scanFile(
	comments []syntax.Comment,
	path string,
	lang language.Language,
	reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	marker := markerSyntax(lang.Comments)
	// A block is the marker line plus every comment line immediately after it, which is
	// the rest of the run.
	for _, run := range lexcomments.Runs(comments) {
		start := slices.IndexFunc(run, func(line lexcomments.Line) bool {
			return lexer.IsSimplificationMarker(line.Text, marker)
		})
		if start < 0 || blockNamesUpgradePath(lang.Comments, textsOf(run[start:])) {
			continue
		}
		findings = append(findings, reporter.At(
			path,
			run[start].No,
			"simplification comment names no upgrade path",
			`add "Upgrade path: ..." or "revisit when ..." to the comment block`,
		))
	}
	return findings
}

func textsOf(lines []lexcomments.Line) []string {
	texts := make([]string, 0, len(lines))
	for _, line := range lines {
		texts = append(texts, line.Text)
	}
	return texts
}

func markerSyntax(spec lexer.CommentSyntax) lexer.CommentSyntax {
	switch {
	case len(spec.Line) > 0:
		return lexer.CommentSyntax{Line: slices.Clone(spec.Line)}
	case len(spec.Blocks) > 0:
		return lexer.CommentSyntax{Line: []string{spec.Blocks[0].Open}}
	}
	return lexer.CommentSyntax{}
}

func blockNamesUpgradePath(spec lexer.CommentSyntax, lines []string) bool {
	words := make([]string, 0, len(lines))
	for _, line := range lines {
		words = append(words, lexer.CommentBody(line, spec))
	}
	// Joined with a space: golines wraps prose, and a label split across two lines is
	// still one label.
	block := strings.ToLower(strings.Join(words, " "))
	return strings.Contains(block, "upgrade path:") || strings.Contains(block, "revisit when")
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "a simplification comment that names no upgrade path",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapComments,
	}
}
