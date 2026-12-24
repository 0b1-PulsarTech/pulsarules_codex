package touched

import (
	"path"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func ModuleDirs(sources source.Provider) []string {
	var dirs []string
	// The provider already drops vendor, node_modules and what git ignores.
	sources.Walk(func(file, _ string) bool {
		if dir := path.Dir(file); path.Base(file) == "go.mod" && gomod.IsPackageDir(dir) {
			dirs = append(dirs, dir)
		}
		return true
	})
	slices.Sort(dirs)
	return dirs
}

func (workspace Workspace) Lists(module string) bool {
	if len(workspace.Uses) == 0 {
		return module == "."
	}
	return slices.ContainsFunc(workspace.Uses, func(use string) bool {
		return path.Clean(filepath.ToSlash(use)) == module
	})
}
