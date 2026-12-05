package singleuse

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func isParamDefault(ctx *pass.Context, decl declaration, owner string) bool {
	if ctx.Syntax == nil {
		return false
	}
	file, ok := ctx.Syntax.Get(decl.File)
	if !ok {
		return false
	}
	for _, fn := range file.Functions {
		if fn.Name == owner && slices.Contains(fn.ParamDefaults, decl.Name) {
			return true
		}
	}
	return false
}
