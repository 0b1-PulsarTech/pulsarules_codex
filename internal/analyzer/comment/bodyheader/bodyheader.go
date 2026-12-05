package bodyheader

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/lexcomments"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const (
	ID            = "body-header-comment"
	paramMinLines = "min_lines"
	needs         = syntax.CapComments | syntax.CapFirstStatement | syntax.CapClosures |
		syntax.CapTestFuncs
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	minLines := cfg.minLines
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		return checkFile(fc, file, analyzer.reporter, minLines)
	})
}

func checkFile(
	fc pass.FileChange, file *syntax.File, reporter finding.Reporter, minLines int,
) []finding.Finding {
	groups := lexcomments.Groups(file.Comments)
	dialect := lexcomments.DialectOf(file.Language)
	var findings []finding.Finding
	for _, fn := range bodySites(fc, file) {
		header := headerGroups(groups, fn, dialect)
		lines := 0
		for _, group := range header {
			lines += group.ProseLines(dialect)
		}
		if len(header) == 0 || lines < minLines {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			header[0][0].Line,
			fmt.Sprintf("%s opens with a %d-line comment block", fn.Name, lines),
			"delete it; a removed doc comment is never moved into the body, "+
				"keep only a one-line why at the statement it explains",
		))
	}
	return findings
}

func bodySites(fc pass.FileChange, file *syntax.File) []syntax.Function {
	var covered, sites []syntax.Function
	for _, fn := range file.Functions {
		if fc.IsTest && fn.Test {
			covered = append(covered, fn)
			continue
		}
		sites = append(sites, fn)
	}
	for _, closure := range file.Closures {
		// A literal inside a test function belongs to test-comment, like the function itself.
		inside := func(fn syntax.Function) bool {
			return closure.Line >= fn.Line && closure.BodyEnd <= fn.BodyEnd
		}
		if !slices.ContainsFunc(covered, inside) {
			sites = append(sites, closure)
		}
	}
	return sites
}

func headerGroups(
	groups []lexcomments.Group, fn syntax.Function, dialect lexer.Dialect,
) []lexcomments.Group {
	limit := fn.BodyEnd
	if fn.FirstStatement > 0 {
		limit = fn.FirstStatement
	}
	var header []lexcomments.Group
	for _, group := range groups {
		first, last := group[0], group[len(group)-1]
		opens := first.Line > fn.BodyStart || first.Line == fn.BodyStart && !first.Own
		closes := last.EndLine < limit || last.EndLine == limit && last.Own
		if opens && closes && !group.IsDirective(dialect) && !group.IsSimplification() {
			header = append(header, group)
		}
	}
	return header
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "effective-go",
		Summary:  "a comment block of min_lines or more lines opening a function body",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Dart, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte,
		},
	}
}
