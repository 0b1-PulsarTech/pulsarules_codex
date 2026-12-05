package testdoc

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const (
	ID    = "test-comment"
	needs = syntax.CapTestFuncs | syntax.CapComments
)

type Analyzer struct {
	reporter finding.Reporter
}

type fileCheck struct {
	fc       pass.FileChange
	groups   []lexcomments.Group
	dialect  lexer.Dialect
	reporter finding.Reporter
	reported map[int]bool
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
	check := fileCheck{
		fc:       fc,
		groups:   lexcomments.Groups(file.Comments),
		dialect:  lexcomments.DialectOf(file.Language),
		reporter: reporter,
		reported: map[int]bool{},
	}
	var findings []finding.Finding
	for _, fn := range file.Functions {
		if !fn.Test {
			continue
		}
		findings = append(findings, check.docFindings(fn)...)
		findings = append(findings, check.bodyFindings(fn)...)
	}
	return findings
}

func (check fileCheck) docFindings(fn syntax.Function) []finding.Finding {
	doc, ok := lexcomments.DocOf(check.groups, fn)
	if !ok || doc.IsDirective(check.dialect) || check.reported[doc[0].Line] {
		return nil
	}
	check.reported[doc[0].Line] = true
	return []finding.Finding{check.reporter.At(
		check.fc.Path,
		doc[0].Line,
		fmt.Sprintf(
			"%s carries a doc comment; test functions and helpers carry no comments", fn.Name,
		),
		doc.Hint(check.dialect, "delete it; the name carries what it does"),
	)}
}

func (check fileCheck) bodyFindings(fn syntax.Function) []finding.Finding {
	var findings []finding.Finding
	for _, body := range check.groups {
		if !body.Inside(fn) || fn.Example && body.IsOutput() || body.IsDirective(check.dialect) ||
			body.IsReasonedDirective(check.dialect) || check.reported[body[0].Line] {
			continue
		}
		// A test callback nested in a suite callback holds the same comment twice.
		check.reported[body[0].Line] = true
		findings = append(findings, check.reporter.At(
			check.fc.Path,
			body[0].Line,
			fmt.Sprintf(
				"comment inside %s; test functions and helpers carry no comments", fn.Name,
			),
			body.Hint(check.dialect, "delete it; the name carries what it does"),
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "comments",
		Needs:    needs,
		Summary:  "a doc comment, or any comment, inside a test function or helper",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript, language.Dart,
		},
	}
}
