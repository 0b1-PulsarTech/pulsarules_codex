package formatdrift

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func appliesTo(ctx *pass.Context, name string) bool {
	// A command that is no registered formatter has no language to miss.
	for _, row := range formatters() {
		if row.name == name {
			return ctx.Applies(row.languages...)
		}
	}
	return true
}
