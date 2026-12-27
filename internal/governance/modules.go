package governance

import (
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/branch"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func scopeToModules(ctx *pass.Context, root string) {
	ctx.Workspace = ctx.Sources
	if !ctx.Modules.Active() {
		return
	}
	ctx.Sources = moduleProvider{root: root, scope: ctx.Modules, next: ctx.Sources}
	ctx.ChangedFiles = slices.DeleteFunc(ctx.ChangedFiles, func(file pass.FileChange) bool {
		isOwned := ctx.Modules.Owns(file.Path)
		if !isOwned {
			ctx.Outside = append(ctx.Outside, file)
		}
		return !isOwned
	})
}

func editedAnalyzers(built []registry.Built, files FileSet) []registry.Built {
	if files != FileSetEdited {
		return built
	}
	return slices.DeleteFunc(built, func(item registry.Built) bool {
		return item.ReadsRepo
	})
}

func moduleAnalyzers(built []registry.Built, scope ModuleScope) []registry.Built {
	if !scope.Active() {
		return built
	}
	// A module run is a fast gate inside a worktree; the full gate and merge judge the branch.
	return slices.DeleteFunc(built, func(item registry.Built) bool { return item.ID == branch.ID })
}

func outsideModules(hits []finding.Finding, scope ModuleScope) []finding.Finding {
	if !scope.Active() {
		return hits
	}
	return slices.DeleteFunc(hits, func(hit finding.Finding) bool {
		return hit.File != "" && !hit.IsBuildError && scope.Excludes(hit.File)
	})
}

type moduleProvider struct {
	root  string
	scope pass.ModuleScope
	next  source.Provider
}

func (provider moduleProvider) Read(path string) ([]byte, bool) {
	rel := path
	if filepath.IsAbs(rel) {
		var err error
		if rel, err = filepath.Rel(provider.root, rel); err != nil {
			return nil, false
		}
	}
	// Root files such as go.work stay readable; only another module's files are hidden.
	if provider.scope.Excludes(rel) {
		return nil, false
	}
	return provider.next.Read(path)
}

func (provider moduleProvider) Walk(fn func(path string, ext string) bool) {
	provider.next.Walk(func(path string, ext string) bool {
		if provider.scope.Owns(path) {
			return fn(path, ext)
		}
		return true
	})
}
