package migrationdml

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const (
	ID         = "migration-dml"
	paramPaths = "paths"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatSyntax)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const (
		configFile   = ".pulsarules.yaml"
		defaultPaths = "**/migrations/**/*.sql"
	)
	configured := ctx.Params(ID).Strings(paramPaths, []string{defaultPaths})
	paths, problems := pass.ParamSet{paramPaths: configured}.Globs(paramPaths)
	var findings []finding.Finding
	for _, problem := range problems {
		findings = append(findings, analyzer.reporter.At(configFile, 0, problem, "fix the param"))
	}
	eligible := func(fc pass.FileChange) bool { return paths.Match(fc.Path) }
	check := func(fc pass.FileChange, src []byte) []finding.Finding {
		return analyzer.checkFile(fc.Path, string(src))
	}
	return append(findings, ctx.EachSource(eligible, check)...)
}

func (analyzer *Analyzer) checkFile(path, src string) []finding.Finding {
	scanned := scan(src)
	var findings []finding.Finding
	for _, stmt := range scanned.statements {
		if stmt.covered {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path,
			stmt.line,
			fmt.Sprintf(
				"%s statement in a migration; migrations change schema, not data",
				stmt.keyword,
			),
			"move the data change to a seed or backfill command, or mark a reference seed with "+
				"`-- pulsarules:"+lexer.MarkerReferenceSeed+" <reason>`",
		))
	}
	for _, mark := range scanned.markers {
		if mark.reason != "" {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path, mark.line,
			"pulsarules:"+lexer.MarkerReferenceSeed+" marker needs a reason",
			"write `-- pulsarules:"+lexer.MarkerReferenceSeed+" <why this data is reference data>`",
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "database", Params: []string{paramPaths}}
}
