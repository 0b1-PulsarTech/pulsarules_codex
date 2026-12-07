package clock

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type (
	measure struct {
		ctx  *pass.Context
		file *syntax.File
	}
)

func (gauge measure) millis(arg syntax.Arg) (float64, bool) {
	if arg.HasMillis {
		return arg.Millis, true
	}
	const maxAliasDepth = 3
	name := arg.Ident
	for range maxAliasDepth {
		item, ok := gauge.constant(name)
		if !ok {
			return 0, false
		}
		if item.HasMillis {
			return item.Millis, true
		}
		name = item.Alias
	}
	return 0, false
}

func (gauge measure) constant(name string) (syntax.Constant, bool) {
	if name == "" {
		return syntax.Constant{}, false
	}
	if idx := slices.IndexFunc(gauge.file.Constants, func(item syntax.Constant) bool {
		return item.Name == name
	}); idx >= 0 {
		return keyOf(gauge.file.Constants[idx]), true
	}
	shared := map[syntax.Constant]bool{}
	for other := range gauge.ctx.RepoUnits(syntax.CapConstants) {
		for _, item := range other.Constants {
			if item.Name == name && item.Exported {
				shared[keyOf(item)] = true
			}
		}
	}
	for key := range shared {
		return key, len(shared) == 1
	}
	return syntax.Constant{}, false
}

func keyOf(item syntax.Constant) syntax.Constant {
	return syntax.Constant{Alias: item.Alias, Millis: item.Millis, HasMillis: item.HasMillis}
}
