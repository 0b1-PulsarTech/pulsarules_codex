package ordertiebreak

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/sqlscan"
)

const (
	ID           = "sql-order-tiebreak"
	paramPaths   = "paths"
	paramUnique  = "unique_columns"
	paramTimeCol = "time_columns"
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
		line, ok := unstableOrder(one, cfg)
		if !ok {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path, line,
			"query "+one.Name+" orders by a non-unique time column with no unique tiebreak",
			"add a unique tiebreak (for example `, id`) so pages and latest reads are stable",
		))
	}
	return findings
}

func unstableOrder(one sqlscan.Query, cfg settings) (int, bool) {
	if one.Command != ":one" && one.Command != ":many" || isBatchName(one.Name) {
		return 0, false
	}
	tokens := sqlscan.Tokenize(one.Body, one.Line+1)
	if sqlscan.HasPair(tokens, "SKIP", "LOCKED") || sqlscan.HasLock(tokens) {
		return 0, false
	}
	paged := sqlscan.HasWord(tokens, "LIMIT", 0) || sqlscan.HasWord(tokens, "OFFSET", 0)
	if one.Command == ":one" && !paged {
		return 0, false
	}
	order, ok := sqlscan.TopOrderBy(tokens)
	if !ok {
		return 0, false
	}
	return order.Line, endsInTimeColumn(order, cfg)
}

func endsInTimeColumn(order sqlscan.OrderBy, cfg settings) bool {
	for _, key := range order.Keys {
		if cfg.unique.Match(sqlscan.KeyColumn(key)) {
			return false
		}
	}
	last := sqlscan.KeyColumn(order.Keys[len(order.Keys)-1])
	return last != "" && cfg.timeCol.Match(last)
}

func isBatchName(name string) bool {
	for _, prefix := range []string{"Claim", "Delete", "Mark"} {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "database",
		Summary:  "a sqlc read query ordered by a time column with no unique tiebreak",
		Severity: "warning",
		Schema:   schema(),
	}
}
