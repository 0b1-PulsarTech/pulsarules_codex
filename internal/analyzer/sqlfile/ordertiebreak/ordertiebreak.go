package ordertiebreak

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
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
	for _, one := range splitQueries(src) {
		line, ok := unstableOrder(one, cfg)
		if !ok {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			path, line,
			"query "+one.name+" orders by a non-unique time column with no unique tiebreak",
			"add a unique tiebreak (for example `, id`) so pages and latest reads are stable",
		))
	}
	return findings
}

func unstableOrder(one query, cfg settings) (int, bool) {
	if one.command != ":one" && one.command != ":many" || isBatchName(one.name) {
		return 0, false
	}
	tokens := tokenize(one.body, one.line+1)
	if hasPair(tokens, "SKIP", "LOCKED") || hasLock(tokens) {
		return 0, false
	}
	paged := hasWord(tokens, "LIMIT", 0) || hasWord(tokens, "OFFSET", 0)
	if one.command == ":one" && !paged {
		return 0, false
	}
	order, ok := topOrderBy(tokens)
	if !ok {
		return 0, false
	}
	return order.line, endsInTimeColumn(order, cfg)
}

func endsInTimeColumn(order orderBy, cfg settings) bool {
	for _, key := range order.keys {
		if cfg.unique.Match(keyColumn(key)) {
			return false
		}
	}
	last := keyColumn(order.keys[len(order.keys)-1])
	return last != "" && cfg.timeCol.Match(last)
}

func hasLock(tokens []token) bool {
	for idx := 0; idx+1 < len(tokens); idx++ {
		if tokens[idx].is("FOR") && (tokens[idx+1].is("UPDATE") ||
			tokens[idx+1].is("NO") || tokens[idx+1].is("SHARE") || tokens[idx+1].is("KEY")) {
			return true
		}
	}
	return false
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
