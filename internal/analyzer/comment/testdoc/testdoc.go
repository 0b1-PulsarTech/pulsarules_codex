package testdoc

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "test-comment"
	needs = syntax.CapTestFuncs | syntax.CapComments
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if !fc.IsTest || fc.Generated {
			return nil
		}
		return checkFile(fc, file, analyzer.reporter)
	})
}

func checkFile(
	fc pass.FileChange, file *syntax.File, reporter finding.Reporter,
) []finding.Finding {
	groups := lexcomments.Groups(file.Comments)
	var findings []finding.Finding
	for _, fn := range file.Functions {
		if !fn.Test {
			continue
		}
		if doc, ok := lexcomments.DocOf(groups, fn); ok && !doc.IsDirective() {
			findings = append(findings, reporter.At(
				fc.Path,
				doc[0].Line,
				fmt.Sprintf(
					"%s carries a doc comment; test functions and helpers carry no comments",
					fn.Name,
				),
				doc.Hint("delete it; the name carries what it does"),
			))
		}
		findings = append(findings, bodyFindings(fc, fn, groups, reporter)...)
	}
	return findings
}

func bodyFindings(
	fc pass.FileChange, fn syntax.Function, groups []lexcomments.Group, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	for _, body := range groups {
		if !body.Inside(fn) || fn.Example && body.IsOutput() || body.IsDirective() {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			body[0].Line,
			fmt.Sprintf(
				"comment inside %s; test functions and helpers carry no comments", fn.Name,
			),
			body.Hint("delete it; the name carries what it does"),
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "comments",
		Needs:     needs,
		Languages: []language.ID{language.Go},
	}
}
