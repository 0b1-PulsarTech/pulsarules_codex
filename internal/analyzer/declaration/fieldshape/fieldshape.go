package fieldshape

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "field-shape"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	changed := changedPaths(ctx)
	var findings []finding.Finding
	for _, item := range collect(ctx, cfg) {
		if changed[item.path] {
			findings = append(findings, analyzer.shapeFindings(ctx, item, cfg)...)
		}
	}
	slices.SortFunc(findings, func(left, right finding.Finding) int {
		return cmp.Or(
			strings.Compare(left.File, right.File), cmp.Compare(left.Line, right.Line),
			strings.Compare(left.Message, right.Message),
		)
	})
	return findings
}

func changedPaths(ctx *pass.Context) map[string]bool {
	changed := map[string]bool{}
	for _, change := range ctx.ChangedFiles {
		if !change.Deleted && !ctx.Skips.SkipsPath(change.Path) {
			changed[change.Path] = true
		}
	}
	return changed
}

func (analyzer *Analyzer) shapeFindings(
	ctx *pass.Context, item unit, cfg settings,
) []finding.Finding {
	perPath, _ := schema().Decode(ctx.ParamsAt(ID, item.path))
	groups := prefixGroups(item.entries, cfg.ignorePrefixes)
	parallel, folded := analyzer.ruleB(item, cfg.minParallel, groups)
	return append(parallel, analyzer.ruleA(item, perPath.minGroup, groups, folded)...)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Summary:   "fields that share a prefix or repeat in parallel inside one shape",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     syntax.CapShapes,
		Languages: []language.ID{language.Go},
	}
}
