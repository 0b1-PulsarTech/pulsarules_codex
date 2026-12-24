package touched

import (
	"fmt"
	"go/build"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type Module struct {
	Dir        string
	IsIsolated bool
	Packages   []string
}

type Selection struct {
	Modules []Module
	Changed []string
	Builds  []Build
}

type Workspace struct {
	Uses       []string
	ConfigPath string
	GoFlags    string
}

type survey struct {
	ctx       *pass.Context
	workspace Workspace
	build     build.Context
	changed   nameSet
	owners    map[string]string
}

func Select(ctx *pass.Context, workspace Workspace) Selection {
	found := &survey{
		ctx: ctx, workspace: workspace, build: buildContext(workspace),
		changed: nameSet{}, owners: map[string]string{},
	}
	names := found.changedNames()
	found.addOutside(names)
	// The build reads what the lint skips, such as vendor and an embedded testdata file.
	found.addFiles(slices.DeleteFunc(slices.Clone(names), ctx.Skips.SkipsPath))
	return Selection{
		Modules: found.modules(), Changed: found.changed.sorted(), Builds: found.builds(names),
	}
}

func (found *survey) addOutside(names []string) {
	unchecked, outside := "the lint", nameSet{}
	isUncompiled := len(names) == 0
	if isUncompiled {
		unchecked = "the lint and the compile check"
	}
	for _, file := range found.ctx.Outside {
		name := filepath.ToSlash(file.Path)
		canBreakBuild := isUncompiled && len(found.changedModules([]string{name})) > 0
		if canBreakBuild || found.isGoInput(name) {
			outside.add(name)
		}
	}
	found.gap(unchecked+" of changed files outside --module", outside)
}

func (found *survey) addFiles(names []string) {
	unbuilt, homeless, configs := nameSet{}, nameSet{}, nameSet{}
	for _, name := range names {
		if found.isLintConfig(name) {
			configs.add(name)
		}
		dir := path.Dir(name)
		if path.Ext(name) != ".go" || gomod.IsHiddenName(path.Base(name)) ||
			!gomod.IsPackageDir(dir) {
			continue
		}
		if _, hasOwner := found.owner(dir); !hasOwner {
			homeless.add(name)
			continue
		}
		if found.exists(name) && !found.isBuilt(name) && found.missingTag(name) == "" {
			unbuilt.add(name)
		}
		// A deleted file still names its package, unless it was the last one there.
		if left, err := filepath.Glob(found.abs(dir, "*.go")); err != nil || len(left) > 0 {
			found.changed.add(dir)
		}
	}
	found.gap("Go files outside any module", homeless)
	found.gap("changed files no build on this platform reads", unbuilt)
	found.gap("the lint of packages with no changed file, after a change to", configs)
}

func (found *survey) changedNames() []string {
	names := nameSet{}
	for _, file := range found.ctx.ChangedFiles {
		names.add(filepath.ToSlash(file.Path))
	}
	for _, rename := range found.ctx.StagedRenames {
		// git status names only the new path, and the package left behind changed as well.
		if found.ctx.Modules.Owns(rename.OldPath) {
			names.add(filepath.ToSlash(rename.OldPath))
		}
	}
	return names.sorted()
}

func (found *survey) isLintConfig(name string) bool {
	return strings.HasPrefix(path.Base(name), ".golangci.") ||
		found.abs(name) == filepath.Clean(found.workspace.ConfigPath)
}

func (found *survey) isGoInput(name string) bool {
	return path.Ext(name) == ".go" || found.isLintConfig(name) ||
		slices.Contains(moduleFiles(), path.Base(name))
}

func moduleFiles() []string { return []string{"go.mod", "go.sum", "go.work", "go.work.sum"} }

func (found *survey) modules() []Module {
	byDir := map[string][]string{}
	for _, dir := range found.changed.sorted() {
		if owner, hasOwner := found.owner(dir); hasOwner {
			byDir[owner] = append(byDir[owner], dir)
		}
	}
	owned := make([]Module, 0, len(byDir))
	for _, dir := range sortedKeys(byDir) {
		owned = append(owned, Module{
			Dir: dir, IsIsolated: !found.isListed(dir), Packages: byDir[dir],
		})
	}
	return owned
}

func (found *survey) isListed(module string) bool {
	if len(found.workspace.Uses) == 0 {
		return module == "."
	}
	return slices.ContainsFunc(found.workspace.Uses, func(use string) bool {
		return path.Clean(filepath.ToSlash(use)) == module
	})
}

func (found *survey) gap(what string, names nameSet) {
	const shown = 5
	if len(names) == 0 {
		return
	}
	listed := names.sorted()
	text := strings.Join(listed[:min(shown, len(listed))], ", ")
	if rest := len(listed) - shown; rest > 0 {
		text += fmt.Sprintf(" and %d more", rest)
	}
	found.ctx.Gaps.Report(what + ": " + text)
}
