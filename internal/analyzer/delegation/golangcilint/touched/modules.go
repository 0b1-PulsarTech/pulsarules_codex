package touched

import (
	"os"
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

func (workspace Workspace) Isolates(module string) bool {
	return !workspace.Lists(module) && !slices.Contains(workspace.Above, module)
}

func ListedBy(project, work string) []string {
	// go env answers "off" or nothing when no go.work applies.
	if !filepath.IsAbs(work) {
		return nil
	}
	//nolint:gosec // G304: work is the go.work the Go toolchain itself would read.
	src, err := os.ReadFile(work)
	if err != nil {
		return nil
	}
	uses, err := gomod.WorkUses(src)
	if err != nil {
		return nil
	}
	listed := make([]string, 0, len(uses))
	for _, use := range uses {
		if !filepath.IsAbs(use) {
			use = filepath.Join(filepath.Dir(work), use)
		}
		if rel, relErr := filepath.Rel(project, use); relErr == nil {
			listed = append(listed, filepath.ToSlash(rel))
		}
	}
	return listed
}
