package clock

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type measure struct {
	style durationStyle
	ctx   *pass.Context
	file  *syntax.File
}

func (gauge measure) millis(arg syntax.Arg) (float64, bool) {
	if total, ok := gauge.style.millis(arg.Text); ok {
		return total, true
	}
	if arg.Ident == "" {
		return 0, false
	}
	value, ok := gauge.constant(arg.Ident)
	if !ok {
		return 0, false
	}
	return gauge.style.millis(value)
}

func (gauge measure) constant(name string) (string, bool) {
	if idx := slices.IndexFunc(gauge.file.Constants, func(item syntax.Constant) bool {
		return item.Name == name
	}); idx >= 0 {
		return gauge.file.Constants[idx].Value, true
	}
	var values []string
	for other := range gauge.ctx.RepoUnits(syntax.CapConstants) {
		for _, item := range other.Constants {
			if item.Name == name && item.Exported {
				values = append(values, item.Value)
			}
		}
	}
	slices.Sort(values)
	values = slices.Compact(values)
	if len(values) != 1 {
		return "", false
	}
	return values[0], true
}
