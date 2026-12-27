package clone

import (
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (state *scanState) addUnseenSiblings() {
	if state.ctx.PathSyntax == nil {
		return
	}
	units := state.pendingGoUnits()
	if len(units) == 0 {
		return
	}
	// A changed-files run sees no generated or unchanged test file, yet their names are the unit's.
	var unseen []string
	state.ctx.Sources.Walk(func(file, ext string) bool {
		if ext == ".go" && units[path.Dir(file)] && !state.seen[file] &&
			!state.ctx.Skips.SkipsPath(file) {
			unseen = append(unseen, file)
		}
		return true
	})
	if len(unseen) == 0 {
		return
	}
	for file := range state.ctx.PathSyntax(unseen).Files() {
		state.own.add(file)
	}
}

func (state *scanState) pendingGoUnits() map[string]bool {
	units := map[string]bool{}
	for key, items := range state.pending {
		if key.lang != language.Go || distinctUnits(items) < 2 {
			continue
		}
		for _, item := range items {
			units[item.unit] = true
		}
	}
	return units
}
