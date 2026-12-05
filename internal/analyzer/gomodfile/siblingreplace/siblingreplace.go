package siblingreplace

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "go-mod-sibling-replace"

const paramIgnore = "ignore"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatArch),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.Sources == nil {
		return nil
	}
	modules, findings := loadModules(ctx, analyzer.reporter)
	cfg, _ := schema().Decode(ctx.Params(ID))
	ignored := cfg.ignore
	for _, mod := range modules {
		if slices.Contains(ignored, mod.path) {
			continue
		}
		direct := siblingImports(mod.imports, mod, modules)
		for _, sibling := range slices.Sorted(maps.Keys(reachable(mod, modules))) {
			if mod.replaced[sibling] || slices.Contains(ignored, sibling) {
				continue
			}
			kind := "transitive"
			if direct[sibling] {
				kind = "direct"
			}
			hit := analyzer.reporter.At(
				mod.goModPath(),
				mod.line,
				fmt.Sprintf(
					"%s imports sibling %s (%s) without a replace",
					mod.path,
					sibling,
					kind,
				),
				fmt.Sprintf("add: replace %s => <relative path to the sibling module>", sibling),
			)
			if kind == "transitive" {
				hit.Severity = finding.SeverityWarning
			}
			findings = append(findings, hit)
		}
	}
	return append(findings, analyzer.manifestFindings(ctx, ignored)...)
}

func siblingImports(imports map[string]bool, mod *module, modules []*module) map[string]bool {
	found := make(map[string]bool)
	for imp := range imports {
		var best *module
		for _, other := range modules {
			if other == mod || (imp != other.path && !strings.HasPrefix(imp, other.path+"/")) {
				continue
			}
			if best == nil || len(other.path) > len(best.path) {
				best = other
			}
		}
		if best != nil {
			found[best.path] = true
		}
	}
	return found
}

func reachable(start *module, modules []*module) map[string]bool {
	byPath := make(map[string]*module, len(modules))
	for _, mod := range modules {
		byPath[mod.path] = mod
	}
	seen := map[string]bool{start.path: true}
	queue := []*module{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		// Tests of a dependency are not part of the importer's build graph.
		edges := current.libImports
		if current == start {
			edges = current.imports
		}
		for sibling := range siblingImports(edges, current, modules) {
			if !seen[sibling] {
				seen[sibling] = true
				queue = append(queue, byPath[sibling])
			}
		}
	}
	delete(seen, start.path)
	return seen
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "build",
		Summary:  "a go.mod that imports a sibling module without a replace",
		Severity: "error",
		Schema:   schema(),
	}
}
