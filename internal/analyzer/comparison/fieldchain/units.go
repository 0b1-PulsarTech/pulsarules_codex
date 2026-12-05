package fieldchain

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const needs = syntax.CapComparisons

func (analyzer *Analyzer) analyzeUnits(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		minFields := cfg.minFields
		var findings []finding.Finding
		for _, chain := range file.Comparisons {
			root, count := widestOperandRoot(chain.Operands)
			if count < minFields {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				chain.Line,
				fmt.Sprintf("%d fields of %s are compared one by one", count, root),
				"compare one value built from those fields, such as a record, or move the "+
					"comparison into the type's own == operator",
			))
		}
		return findings
	})
}

func widestOperandRoot(operands []syntax.ComparedField) (root string, count int) {
	fieldsByRoot := map[string]map[string]bool{}
	for _, operand := range operands {
		if fieldsByRoot[operand.Root] == nil {
			fieldsByRoot[operand.Root] = map[string]bool{}
		}
		fieldsByRoot[operand.Root][operand.Field] = true
	}
	for name, fields := range fieldsByRoot {
		if len(fields) > count || (len(fields) == count && name < root) {
			root, count = name, len(fields)
		}
	}
	return root, count
}
