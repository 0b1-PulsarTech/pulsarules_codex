package gosrc

import "slices"

type Binding struct {
	OldPaths  map[string]string
	NewPaths  map[string]string
	Moves     []MoveInfo
	Captures  CaptureSets
	Ambiguous map[string]bool
	IsUnknown bool
}

func (binding Binding) allows(qualifier, name string) bool {
	if binding.Ambiguous[qualifier] {
		return false
	}
	oldPath, newPath := binding.OldPaths[qualifier], binding.NewPaths[qualifier]
	if oldPath == newPath {
		if oldPath == "" {
			return !binding.IsUnknown
		}
		return !binding.movedAway(oldPath, name)
	}
	return slices.ContainsFunc(binding.Moves, func(info MoveInfo) bool {
		return oldPath != "" && info.Old.Full == oldPath && info.New.Full == newPath &&
			info.Decls[name]
	})
}

func (binding Binding) movedAway(importPath, name string) bool {
	return slices.ContainsFunc(binding.Moves, func(info MoveInfo) bool {
		return info.Old.Full == importPath && info.New.Full != importPath && info.Decls[name]
	})
}

type MoveSide struct{ Dir, Full, Pkg string }

type MoveInfo struct {
	Old, New MoveSide
	Decls    map[string]bool
}
