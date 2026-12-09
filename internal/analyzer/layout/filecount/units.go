package filecount

import (
	"path"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const unitNeeds = syntax.CapHeader

func headerUnits(ctx *pass.Context, wanted map[string]bool) map[string]*syntax.File {
	if ctx.Syntax == nil && ctx.RepoSyntax == nil {
		return nil
	}
	units := make(map[string]*syntax.File)
	for file := range ctx.RepoUnits(unitNeeds) {
		if wanted[path.Dir(file.Path)] {
			units[file.Path] = file
		}
	}
	return units
}
