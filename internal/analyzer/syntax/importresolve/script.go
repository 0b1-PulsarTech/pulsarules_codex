package importresolve

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
)

func tsCandidates(base string) []string {
	trimmed := base
	for _, ext := range []string{".js", ".jsx", ".mjs"} {
		trimmed = strings.TrimSuffix(trimmed, ext)
	}
	exts := []string{".ts", ".tsx", ".js", ".jsx", ".mjs", ".svelte"}
	const variantsPerExt = 3
	candidates := make([]string, 0, 1+variantsPerExt*len(exts))
	candidates = append(candidates, base)
	for _, ext := range exts {
		candidates = append(candidates, trimmed+ext, base+ext, base+"/index"+ext)
	}
	return candidates
}

func (index Index) resolveTS(base string) (string, bool) {
	for _, candidate := range tsCandidates(base) {
		if index.known[candidate] {
			return candidate, true
		}
	}
	return "", false
}

func (index Index) resolveAlias(importer, literal string) (string, bool) {
	if index.finder == nil {
		return "", false
	}
	_, aliases := index.finder.Lookup(importer)
	usable := make([]pathalias.Alias, 0, len(aliases))
	for _, alias := range aliases {
		if alias.Origin != pathalias.OriginKit && alias.Usable() && alias.Serves(importer) {
			usable = append(usable, alias)
		}
	}
	best, found := pathalias.Best(usable, literal)
	if !found {
		return "", false
	}
	target, _ := best.Resolve(literal)
	return index.resolveTS(strings.TrimPrefix(target, "./"))
}
