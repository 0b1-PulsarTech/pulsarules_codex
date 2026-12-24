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
	IsWhole    bool
	Packages   []string
}

type Selection struct {
	Modules []Module
	Changed []string
}

type Workspace struct {
	Uses       []string
	ConfigPath string
}

type survey struct {
	ctx       *pass.Context
	workspace Workspace
	build     build.Context
	changed   nameSet
	altered   nameSet
	whole     nameSet
	owners    map[string]string
}

func Select(ctx *pass.Context, workspace Workspace) Selection {
	found := &survey{
		ctx: ctx, workspace: workspace, build: buildContext(workspace.ConfigPath),
		changed: nameSet{}, altered: nameSet{}, whole: nameSet{}, owners: map[string]string{},
	}
	outside := nameSet{}
	for _, file := range ctx.Outside {
		if name := filepath.ToSlash(file.Path); found.isGoInput(name) {
			outside.add(name)
		}
	}
	found.gap("changed files outside --module", outside)
	found.addFiles()
	packages := slices.Concat(found.changed.sorted(), found.importers())
	return Selection{Modules: found.modules(packages), Changed: found.changed.sorted()}
}

func (found *survey) addFiles() {
	tagged, homeless := nameSet{}, nameSet{}
	for _, name := range found.changedNames() {
		if path.Ext(name) != ".go" {
			found.addManifest(name)
			continue
		}
		dir := path.Dir(name)
		if gomod.IsHiddenName(path.Base(name)) || !gomod.IsPackageDir(dir) {
			continue
		}
		if _, hasOwner := found.owner(dir); !hasOwner {
			homeless.add(name)
			continue
		}
		if !strings.HasSuffix(name, "_test.go") {
			found.altered.add(dir)
		}
		if found.exists(name) && !found.builds(name) {
			tagged.add(name)
		}
		// A deleted file still names its package, unless it was the last one there.
		if left, err := filepath.Glob(found.abs(dir, "*.go")); err != nil || len(left) > 0 {
			found.changed.add(dir)
		}
	}
	found.gap("Go files outside any module", homeless)
	found.gap("changed files the build tags leave out", tagged)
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
	return slices.DeleteFunc(names.sorted(), found.ctx.Skips.SkipsPath)
}

func (found *survey) addManifest(name string) {
	dir := path.Dir(name)
	switch {
	case !found.isGoInput(name) || !gomod.IsPackageDir(dir):
	case path.Base(name) == "go.mod" && !found.exists(name):
		found.gap("the importers of a removed module", nameSet{dir: true})
	case path.Base(name) == "go.mod":
		found.whole.add(dir)
		if len(found.workspace.Uses) > 1 {
			found.gap("the other go.work modules, after a go.mod change", nameSet{name: true})
		}
	case path.Base(name) == "go.sum":
		found.whole.add(dir)
	default:
		found.gap("the packages with no changed file, after a change to", nameSet{name: true})
	}
}

func (found *survey) isGoInput(name string) bool {
	base := path.Base(name)
	return path.Ext(name) == ".go" || strings.HasPrefix(base, ".golangci.") ||
		slices.Contains([]string{"go.mod", "go.sum", "go.work", "go.work.sum"}, base) ||
		found.abs(name) == filepath.Clean(found.workspace.ConfigPath)
}

func (found *survey) modules(packages []string) []Module {
	byDir := map[string][]string{}
	for dir := range found.whole {
		// A go.sum without its go.mod is no module.
		if owner, hasOwner := found.owner(dir); hasOwner && owner == dir {
			byDir[dir] = nil
		}
	}
	for _, dir := range packages {
		if owner, hasOwner := found.owner(dir); hasOwner {
			byDir[owner] = append(byDir[owner], dir)
		}
	}
	owned := make([]Module, 0, len(byDir))
	for _, dir := range sortedKeys(byDir) {
		slices.Sort(byDir[dir])
		owned = append(owned, Module{
			Dir: dir, IsIsolated: !found.isListed(dir), IsWhole: found.whole[dir],
			Packages: slices.Compact(byDir[dir]),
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
