package touched

import (
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type Build struct {
	Dir        string
	IsIsolated bool
	Patterns   []string
	Tags       []string
}

// One build root for every module go.work lists; the others are their own.
const workspaceDir = ""

func (found *survey) builds(names []string) []Build {
	modules, tagged := found.goFiles()
	affected := found.affected(names, modules)
	planned := make([]Build, 0, len(affected))
	for _, dir := range affected.sorted() {
		planned = append(planned, found.moduleBuild(dir))
	}
	for _, tag := range sortedKeys(tagged) {
		planned = append(planned, found.tagBuilds(tag, tagged[tag], affected)...)
	}
	return planned
}

func (found *survey) tagBuilds(tag string, packages, affected nameSet) []Build {
	patterns := map[string][]string{}
	for _, pkg := range packages.sorted() {
		owner, _ := found.owner(pkg)
		if root := found.buildRoot(owner); affected[root] {
			patterns[root] = append(patterns[root], relativePattern(root, pkg))
		}
	}
	planned := make([]Build, 0, len(patterns))
	for _, root := range sortedKeys(patterns) {
		planned = append(planned, Build{
			Dir: root, IsIsolated: found.isAlone(root), Patterns: patterns[root],
			Tags: append(slices.Clone(found.build.BuildTags), tag),
		})
	}
	return planned
}

func (found *survey) moduleBuild(root string) Build {
	build := Build{
		Dir: root, IsIsolated: found.isAlone(root), Patterns: []string{"./..."},
		Tags: found.build.BuildTags,
	}
	if root == workspaceDir && len(found.workspace.Uses) > 0 {
		build.Patterns = nil
		for _, use := range found.workspace.Uses {
			build.Patterns = append(
				build.Patterns, relativePattern(root, path.Join(filepath.ToSlash(use), "...")),
			)
		}
	}
	return build
}

func (found *survey) isAlone(root string) bool {
	return root != workspaceDir && found.workspace.Isolates(root)
}

func relativePattern(root, pkg string) string {
	rel, err := filepath.Rel(filepath.FromSlash(root), filepath.FromSlash(pkg))
	if err != nil {
		return pkg
	}
	return "./" + filepath.ToSlash(rel)
}

func (found *survey) buildRoot(module string) string {
	if found.workspace.Lists(module) {
		return workspaceDir
	}
	return module
}

func (found *survey) goFiles() (modules nameSet, tagged map[string]nameSet) {
	modules, tagged = nameSet{}, map[string]nameSet{}
	if found.ctx.Workspace == nil {
		return modules, tagged
	}
	found.ctx.Workspace.Walk(func(name, ext string) bool {
		dir := path.Dir(name)
		if ext != ".go" || gomod.IsHiddenName(path.Base(name)) || !gomod.IsPackageDir(dir) {
			return true
		}
		owner, hasOwner := found.owner(dir)
		if !hasOwner {
			return true
		}
		modules.add(owner)
		if found.isBuilt(name) {
			return true
		}
		if tag := found.missingTag(name); tag != "" {
			if tagged[tag] == nil {
				tagged[tag] = nameSet{}
			}
			tagged[tag].add(dir)
		}
		return true
	})
	return modules, tagged
}

func (found *survey) affected(names []string, modules nameSet) nameSet {
	changed, roots := found.changedModules(names), nameSet{}
	for hasGrown := true; hasGrown; {
		hasGrown = false
		for module := range modules {
			if !changed[module] && found.dependsOn(module, changed) {
				changed.add(module)
				hasGrown = true
			}
		}
	}
	for module := range changed {
		switch {
		case found.exists(path.Join(module, "go.mod")):
			roots.add(found.buildRoot(module))
		case len(found.workspace.Uses) > 0:
			roots.add(workspaceDir)
		}
	}
	return roots
}

func (found *survey) changedModules(names []string) nameSet {
	modules := nameSet{}
	for _, name := range names {
		dir := path.Dir(name)
		isInPackage := gomod.IsPackageDir(dir)
		for !gomod.IsPackageDir(dir) {
			dir = path.Dir(dir)
		}
		if owner, hasOwner := found.owner(dir); hasOwner {
			modules.add(owner)
		}
		// A removed go.mod, or the go.work itself, may own no module that is still there.
		if isInPackage && slices.Contains(moduleFiles(), path.Base(name)) {
			modules.add(dir)
		}
	}
	return modules
}

func (found *survey) dependsOn(module string, changed nameSet) bool {
	src, err := os.ReadFile(found.abs(module, "go.mod"))
	if err != nil {
		return false
	}
	return slices.ContainsFunc(gomod.LocalReplaces(src), func(target string) bool {
		return changed[path.Join(module, filepath.ToSlash(target))]
	})
}
