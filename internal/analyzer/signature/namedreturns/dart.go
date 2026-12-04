package namedreturns

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (analyzer *Analyzer) analyzeDart(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(syntax.CapResults,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if fc.Generated || file.Language != language.Dart {
				return nil
			}
			var findings []finding.Finding
			for _, site := range file.Signatures {
				dup, found := duplicateRecordType(site.Results)
				if !found {
					continue
				}
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					site.Line,
					fmt.Sprintf(
						"%s returns a record with more than one unnamed %s, "+
							"so only the order tells them apart",
						site.Name, dup,
					),
					"name the record fields so the signature says which is which",
				))
			}
			return findings
		})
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
