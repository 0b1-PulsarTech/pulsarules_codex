package governance

import (
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sqlsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/discovery"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func maxGateFor(scope Scope) registry.Gate {
	switch scope {
	case ScopeHistory:
		// Only a rewrite or publish check reads the range, so it alone runs every gate.
		return registry.GateHistory
	case ScopeCommit:
		// The pre-commit and commit-msg hooks run it, so only the fast static gate may.
		return registry.GateStatic
	case ScopeChanged:
		// golangci-lint and delegated commands need the whole project; branch-name guards a push.
		return registry.GateArch
	default:
		return registry.GateFullOnly
	}
}

type providerFactory func(*astcache.Cache) []syntax.Provider

func defaultProviders(cache *astcache.Cache) []syntax.Provider {
	return []syntax.Provider{
		gosyntax.New(cache), dartsyntax.New(), tssyntax.New(), treesyntax.New(), sqlsyntax.New(),
	}
}

func (sess *Session) attachSources(ctx *pass.Context) {
	ctx.Sources, ctx.Skips = discovery.Listed(
		sess.repo, sess.skips, sess.gitSkips, sess.logger)
	if len(ctx.Modules) > 0 {
		ctx.Sources = moduleProvider{
			root: sess.repo.Root(), modules: ctx.Modules, next: ctx.Sources,
		}
		ctx.ChangedFiles = slices.DeleteFunc(ctx.ChangedFiles, func(file pass.FileChange) bool {
			return !inModule(ctx.Modules, file.Path)
		})
	}
}

type moduleProvider struct {
	root    string
	modules []string
	next    source.Provider
}

func (provider moduleProvider) Read(path string) ([]byte, bool) {
	rel := path
	if filepath.IsAbs(rel) {
		var err error
		if rel, err = filepath.Rel(provider.root, rel); err != nil {
			return nil, false
		}
	}
	if !inModule(provider.modules, rel) {
		return nil, false
	}
	return provider.next.Read(path)
}

func (provider moduleProvider) Walk(fn func(path string, ext string) bool) {
	provider.next.Walk(func(path string, ext string) bool {
		if inModule(provider.modules, path) {
			return fn(path, ext)
		}
		return true
	})
}

func inModule(modules []string, path string) bool {
	clean := filepath.Clean(path)
	for _, module := range modules {
		if clean == module || strings.HasPrefix(clean, module+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

type Repository interface {
	registry.Repository
	discovery.Lister
	WorktreeStatus() (vcs.Status, error)
	RangeChanges(rng string) ([]vcs.Change, error)
	StagedRenames(minScore int) ([]vcs.Rename, error)
	RecentSubjects(limit int) ([]string, error)
	HeadAuthorEpoch() (int64, bool, error)
}

func (sess *Session) languageProbe(root string) func(language.ID) bool {
	found := sync.OnceValue(func() detect.Set {
		// The same detection facts uses, so a nested go.mod or pubspec counts.
		res, err := detect.Detect(root, detect.Options{
			Lister:    sess.repo,
			MaxDepth:  detect.DefaultMaxDepth,
			ListSkips: sess.gitSkips,
			WalkSkips: sess.skips,
		})
		if err != nil {
			return detect.NewSet(detect.All()...)
		}
		return res.Set
	})
	return func(id language.ID) bool { return found().Has(id) }
}
