package filecount

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"

type srcInfo struct {
	pkg string
	ent bool
}

func inspectSource(file *syntax.File) srcInfo {
	if file == nil {
		return srcInfo{}
	}
	return srcInfo{pkg: file.Package, ent: file.Caps.Has(syntax.CapShapes) && inspectEnt(file)}
}
