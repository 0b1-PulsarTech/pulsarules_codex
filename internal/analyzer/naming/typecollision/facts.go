package typecollision

import (
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/rolesuffix"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func collectFacts(ctx *pass.Context, suffixes, allowed []string) map[string][]site {
	sites := map[string][]site{}
	for file := range ctx.RepoUnits(syntax.CapNames) {
		if ctx.TestClassifier.IsTest(file.Path) || isVendored(file.Path) ||
			(ctx.Sources != nil && isGenerated(ctx, file.Path)) {
			continue
		}
		for _, name := range file.Names {
			if name.Kind != syntax.NameType || !name.Exported || name.Alias || name.Local ||
				slices.Contains(allowed, name.Name) ||
				!rolesuffix.Qualifies(name.Name, suffixes) {
				continue
			}
			sites[name.Name] = append(sites[name.Name], site{
				file: file.Path, dir: path.Dir(file.Path), line: name.Line,
			})
		}
	}
	return sites
}

func isVendored(file string) bool {
	return slices.Contains(strings.Split(file, "/"), "vendor")
}
