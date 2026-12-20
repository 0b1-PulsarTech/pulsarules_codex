package governance

import (
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func scopeToModules(ctx *pass.Context, root string) {
	if !ctx.Modules.Active() {
		return
	}
	ctx.Sources = moduleProvider{root: root, scope: ctx.Modules, next: ctx.Sources}
	ctx.ChangedFiles = slices.DeleteFunc(ctx.ChangedFiles, func(file pass.FileChange) bool {
		return !ctx.Modules.Owns(file.Path)
	})
}

func outsideModules(hits []finding.Finding, scope ModuleScope) []finding.Finding {
	if !scope.Active() {
		return hits
	}
	return slices.DeleteFunc(hits, func(hit finding.Finding) bool {
		return hit.File != "" && scope.Excludes(hit.File)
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
