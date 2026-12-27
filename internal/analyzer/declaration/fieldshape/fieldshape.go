package fieldshape

import (
	"cmp"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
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
	units := collect(ctx, cfg)
	var findings []finding.Finding
	for _, item := range units {
		if changed[item.Path] {
			findings = append(findings, analyzer.shapeFindings(ctx, item, cfg)...)
		}
	}
	judge := judgeOf(ctx, units, cfg)
	findings = append(findings, analyzer.repeatedFindings(units, cfg, judge, changed)...)
	findings = append(findings, analyzer.stampFindings(units, cfg, judge, changed)...)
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
	if cfg.skipTagged && item.tagged {
		return nil
	}
	perPath, _ := schema().Decode(ctx.ParamsAt(ID, item.Path))
	groups := prefixGroups(item.entries, cfg.ignorePrefixes)
	if cfg.skipFuncGroups {
		groups = slices.DeleteFunc(groups, group.allFunc)
	}
	if cfg.skipBounds {
		groups = slices.DeleteFunc(groups, group.isBound)
	}
	parallel, folded := analyzer.ruleB(item, cfg.parallelShared, groups)
	return append(parallel, analyzer.ruleA(item, perPath.groupSize, groups, folded)...)
}

func judgeOf(ctx *pass.Context, units []unit, cfg settings) mirror.Judge {
	wanted := map[syntax.TypeRef]bool{}
	for idx := range units {
		wanted[syntax.TypeRef{Package: units[idx].pkg, Name: units[idx].Name}] = true
	}
	flows := mirror.NewFlows(ctx.RepoUnits(syntax.CapTypeFlows), wanted)
	return mirror.NewJudge(cfg.mirror, flows, cfg.repeatedShared)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "types",
		Summary:   "fields that share a prefix, repeat in parallel or repeat in another shape",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     syntax.CapShapes | syntax.CapTypeFlows,
		ReadsRepo: true,
		Languages: []language.ID{
			language.Go, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Dart,
		},
	}
}
