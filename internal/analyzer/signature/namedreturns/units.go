package namedreturns

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (analyzer *Analyzer) analyzeUnits(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(syntax.CapResults,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated {
				return nil
			}
			var findings []finding.Finding
			for _, site := range resultSites(file) {
				dup, found := duplicateRecordType(site.Results)
				if !found {
					continue
				}
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					site.Line,
					fmt.Sprintf(
						"%s returns %smore than one unnamed %s, "+
							"so only the order tells them apart",
						site.Name, container(file.Language), dup,
					),
					"name the "+resultNoun(file.Language)+
						" so the signature says which is which",
				))
			}
			return findings
		})
}

func resultSites(file *syntax.File) []syntax.Signature {
	sites := slices.Clone(file.Signatures)
	for _, fn := range file.Functions {
		sites = append(sites, syntax.Signature{Name: fn.Name, Line: fn.Line, Results: fn.Results})
	}
	slices.SortStableFunc(sites, func(left, right syntax.Signature) int {
		return cmp.Compare(left.Line, right.Line)
	})
	return slices.CompactFunc(sites, func(left, right syntax.Signature) bool {
		return left.Line == right.Line && left.Name == right.Name
	})
}

func container(lang language.ID) string {
	switch lang {
	case language.Go:
		return ""
	case language.Dart:
		return "a record with "
	}
	return "a tuple with "
}

func resultNoun(lang language.ID) string {
	if lang == language.Go {
		return "results"
	}
	return "fields"
}

func duplicateRecordType(results []syntax.Result) (string, bool) {
	// Naming even one positional field names the record for its readers.
	if len(results) < 2 || slices.ContainsFunc(results, func(res syntax.Result) bool {
		return res.Name != ""
	}) {
		return "", false
	}
	seen := make(map[string]bool, len(results))
	for _, res := range results {
		if seen[res.Type] {
			return res.Type, true
		}
		seen[res.Type] = true
	}
	return "", false
}
