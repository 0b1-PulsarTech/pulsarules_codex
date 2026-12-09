package fieldchain

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID               = "field-chain-compare"
	paramMinFields   = "min_fields"
	defaultMinFields = 3
	needs            = syntax.CapComparisons
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		hint := hintFor(file.Language)
		var findings []finding.Finding
		for _, chain := range file.Comparisons {
			root, count := widestOperandRoot(chain.Operands)
			if count < cfg.minFields {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				chain.Line,
				fmt.Sprintf("%d fields of %s are compared one by one", count, root),
				hint,
			))
		}
		return findings
	})
}

func hintFor(lang language.ID) string {
	if lang == language.Go {
		return "build the whole expected value and compare it with == or !=; for a " +
			"non-comparable type use slices.Equal or maps.Equal per field"
	}
	return "compare one value built from those fields, such as a record, or move " +
		"the comparison into the type's own == operator"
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

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "types",
		Summary:  "a comparison that checks min_fields fields one by one",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Dart, language.TypeScript, language.JavaScript,
			language.Svelte, language.Python,
		},
	}
}
