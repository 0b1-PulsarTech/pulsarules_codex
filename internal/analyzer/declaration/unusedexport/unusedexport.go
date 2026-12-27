package unusedexport

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "unused-export"
	needs = syntax.CapNames | syntax.CapFunctions
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	const suggestion = "if another repository uses it, list its path under public; otherwise delete it"
	cfg, _ := schema().Decode(ctx.Params(ID))
	var found []candidate
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		found = append(found, candidatesIn(fc, file, cfg)...)
		return nil
	})
	repo := ctx.Workspace
	if repo == nil {
		repo = ctx.Sources
	}
	if len(found) == 0 || repo == nil {
		return nil
	}
	wanted := make(map[string]bool, len(found))
	for _, item := range found {
		wanted[item.name.Name] = true
		wanted[item.module] = true
	}
	for _, name := range loaderNames() {
		wanted[name] = true
	}
	counts := countMentions(repo, wanted)
	libraries := newLibraries(repo)
	var findings []finding.Finding
	for _, item := range found {
		if counts[item.name.Name] != 1 || counts.loadsByPath(item.module) {
			continue
		}
		if libraries.publishes(item.file, item.lang) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			item.file,
			item.name.Line,
			fmt.Sprintf("exported %s %s is never used", item.name.Kind, item.name.Name),
			suggestion,
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "minimalism",
		Summary:  "an exported function or type whose name appears only at its declaration",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}
