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

	constantKey struct {
		alias     string
		millis    float64
		hasMillis bool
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
		if item.hasMillis {
			return item.millis, true
		}
		name = item.alias
	}
	return 0, false
}

func (gauge measure) constant(name string) (constantKey, bool) {
	if name == "" {
		return constantKey{}, false
	}
	if idx := slices.IndexFunc(gauge.file.Constants, func(item syntax.Constant) bool {
		return item.Name == name
	}); idx >= 0 {
		return keyOf(gauge.file.Constants[idx]), true
	}
	shared := map[constantKey]bool{}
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
	return constantKey{}, false
}

func keyOf(item syntax.Constant) constantKey {
	return constantKey{alias: item.Alias, millis: item.Millis, hasMillis: item.HasMillis}
}
