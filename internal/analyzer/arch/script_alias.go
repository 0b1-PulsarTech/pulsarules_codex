package arch

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
)

func (index moduleIndex) resolveAlias(file *syntax.File, literal string) (string, bool) {
	if index.finder == nil {
		return "", false
	}
	_, aliases := index.finder.Lookup(file.Path)
	usable := make([]pathalias.Alias, 0, len(aliases))
	for _, alias := range aliases {
		if alias.Origin != pathalias.OriginKit && alias.Usable() && alias.Serves(file.Path) {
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
