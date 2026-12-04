package specsrc

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/pathalias"
)

func AliasStems(importer string, read func(string) ([]byte, bool)) func(string) (string, bool) {
	if Family(importer) != "script" {
		return nil
	}
	_, aliases := pathalias.NewFinder(read).Lookup(importer)
	usable := make([]pathalias.Alias, 0, len(aliases))
	for _, alias := range aliases {
		if alias.Usable() && alias.Serves(importer) {
			usable = append(usable, alias)
		}
	}
	return func(spec string) (string, bool) {
		best, found := pathalias.Best(usable, spec)
		if !found {
			return "", false
		}
		target, _ := best.Resolve(spec)
		return StemOf(strings.TrimPrefix(target, "./")), true
	}
}
