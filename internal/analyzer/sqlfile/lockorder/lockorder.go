package lockorder

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/sqlscan"
)

const (
	ID          = "sql-lock-order"
	paramUnique = "unique_columns"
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
	eligible := func(fc pass.FileChange) bool { return cfg.paths.Match(fc.Path) }
	check := func(fc pass.FileChange, src []byte) []finding.Finding {
		return analyzer.checkFile(fc.Path, string(src), cfg)
	}
	return append(findings, ctx.EachSource(eligible, check)...)
}

func (analyzer *Analyzer) checkFile(path, src string, cfg settings) []finding.Finding {
	var findings []finding.Finding
	for _, one := range sqlscan.SplitQueries(src) {
		if one.Command == ":one" {
			continue
		}
		tokens := sqlscan.Tokenize(one.Body, one.Line+1)
		for _, lock := range sqlscan.Locks(tokens) {
			if !unorderedLock(tokens, lock, cfg) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				path, lock.Line,
				"query "+one.Name+" locks several rows with no ORDER BY id before the lock "+
					"and no SKIP LOCKED: two transactions can lock them in different orders and deadlock",
				"add `ORDER BY id` before `FOR UPDATE`, or `SKIP LOCKED` for a claim queue",
			))
		}
	}
	return findings
}

func unorderedLock(tokens []sqlscan.Token, lock sqlscan.Lock, cfg settings) bool {
	if lock.SkipLocked {
		return false
	}
	scope := sqlscan.ScopeOf(tokens, lock.Index)
	if sqlscan.LimitsToOne(scope) || slices.ContainsFunc(
		sqlscan.EqualityColumns(scope), cfg.unique.Match,
	) {
		return false
	}
	order, ok := sqlscan.TopOrderBy(scope)
	if !ok {
		return true
	}
	for _, key := range order.Keys {
		if cfg.unique.Match(sqlscan.KeyColumn(key)) {
			return false
		}
	}
	return true
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "database",
		Summary:  "a sqlc query that locks several rows with no unique ORDER BY and no SKIP LOCKED",
		Severity: "warning",
		Schema:   schema(),
	}
}
