package tablefile

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID           = "table-per-file"
	paramPaths   = "paths"
	paramExclude = "exclude"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, problems := schema().Decode(ctx.Params(ID))
	var findings []finding.Finding
	for _, problem := range problems {
		findings = append(findings, analyzer.reporter.At(
			".pulsarules.yaml", 0, problem, "fix the param",
		))
	}
	check := func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if !cfg.paths.Match(fc.Path) || cfg.exclude.Match(fc.Path) {
			return nil
		}
		return analyzer.checkFile(fc.Path, file.Statements)
	}
	return append(findings, ctx.EachUnit(syntax.CapStatements, check)...)
}

func (analyzer *Analyzer) checkFile(path string, stmts []syntax.Statement) []finding.Finding {
	var (
		tables []string
		second int
	)
	for _, stmt := range stmts {
		if stmt.Kind != syntax.StmtCreateTable || slices.Contains(tables, stmt.Table) {
			continue
		}
		tables = append(tables, stmt.Table)
		if len(tables) == 2 {
			second = stmt.Line
		}
	}
	if len(tables) < 2 {
		return nil
	}
	return []finding.Finding{analyzer.reporter.At(
		path, second,
		fmt.Sprintf("file creates %d tables (%s); keep one table per file",
			len(tables), strings.Join(tables, ", ")),
		"move each extra CREATE TABLE, with its indexes, into a file named for its table",
	)}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "database",
		Summary:   "a schema SQL file that creates more than one table",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     syntax.CapStatements,
		Languages: []language.ID{language.SQL},
	}
}
