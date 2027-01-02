package governance

import (
	"errors"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/batched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sqlsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/discovery"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/memorybudget"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func maxGateFor(req Request) registry.Gate {
	switch req.Scope {
	case ScopeHistory:
		// Only a rewrite or publish check reads the range, so it alone runs every gate.
		return registry.GateHistory
	case ScopeCommit:
		// The pre-commit and commit-msg hooks run it, so only the fast static gate may.
		return registry.GateStatic
	case ScopeChanged:
		// The hook answers every turn, and a run over every file has no changed package to lint.
		if req.Origin == OriginHook || req.Files == FileSetAll {
			return registry.GateArch
		}
		return registry.GateLint
	default:
		return registry.GateFullOnly
	}
}

type providerFactory func() []syntax.Provider

func defaultProviders() []syntax.Provider {
	return []syntax.Provider{
		batched.New(memorybudget.ParseBatch()), dartsyntax.New(), tssyntax.New(),
		treesyntax.New(), sqlsyntax.New(),
	}
}

func (sess *Session) attachSources(ctx *pass.Context) {
	ctx.Sources, ctx.Skips = discovery.Listed(
		sess.repo, sess.skips, sess.gitSkips, sess.logger)
	root := sess.repo.Root()
	ctx.Probe = ctx.Sources
	ctx.Sources = source.NewReportingProvider(ctx.Probe, root, sess.unreadNoter(ctx, root))
	if len(ctx.Staged) > 0 {
		ctx.Sources = source.NewOverlayProvider(ctx.Sources, root, ctx.Staged)
		ctx.Probe = source.NewOverlayProvider(ctx.Probe, root, ctx.Staged)
	}
	scopeToModules(ctx, sess.repo.Root())
}

func (sess *Session) unreadNoter(ctx *pass.Context, root string) func(rel string) {
	var warned sync.Once
	return func(rel string) {
		// A removed file is still named by the change list and has nothing to read.
		if !presentIn(root)(rel) {
			return
		}
		isJudged := slices.ContainsFunc(ctx.ChangedFiles, func(file pass.FileChange) bool {
			return file.Path == rel
		})
		if isJudged {
			ctx.Unread.Note(rel, "file could not be opened")
			return
		}
		// A neighbour only gives context to a rule, so it must not bar a change that leaves it alone.
		warned.Do(func() {
			sess.logger.Warn("a file outside the change could not be opened", "path", rel)
		})
	}
}

func (sess *Session) changedFiles(
	ctx *pass.Context, req Request,
) ([]pass.FileChange, map[string][]byte) {
	if changes, ranged := sess.rangeChanges(req); ranged {
		return discovery.FromChanges(changes, sess.classifier), nil
	}
	status := req.Status
	if status == nil {
		fetched, err := sess.repo.WorktreeStatus()
		if err != nil {
			sess.logger.Warn("worktree status unavailable", slog.Any("error", err))
			ctx.Gaps.Report("the changed files: git status failed")
			return nil, nil
		}
		status = &fetched
	}
	if req.Scope != ScopeCommit {
		return discovery.FromChanges(status.Changes, sess.classifier), nil
	}
	changes := slices.DeleteFunc(slices.Clone(status.Changes), func(change vcs.Change) bool {
		return !change.Staged
	})
	staged, err := sess.repo.StagedContents(*status)
	if err != nil {
		sess.logger.Warn("staged contents unavailable, reading disk", slog.Any("error", err))
	}
	sess.noteUnstaged(ctx, changes, staged)
	return discovery.FromChanges(changes, sess.classifier), staged
}

func (sess *Session) noteUnstaged(
	ctx *pass.Context, changes []vcs.Change, staged map[string][]byte,
) {
	for _, change := range changes {
		if _, isRead := staged[change.Path]; isRead || !change.ReadsIndex() {
			continue
		}
		// A submodule has no content to take, whether or not its directory is still on disk.
		const gitlink = "160000"
		if mode, _, err := sess.repo.Entry(vcs.Staged, change.Path); err == nil && mode == gitlink {
			continue
		}
		ctx.Unread.Note(change.Path, "staged content is missing from git")
	}
}

type Repository interface {
	registry.Repository
	discovery.Lister
	WorktreeStatus() (vcs.Status, error)
	StagedContents(status vcs.Status) (map[string][]byte, error)
	RangeChanges(rng string) ([]vcs.Change, error)
	StagedRenames(minScore int) ([]vcs.Rename, error)
	RecentSubjects(limit int) ([]string, error)
	HeadAuthorEpoch() (int64, bool, error)
}

func (sess *Session) languageProbe(root string) func(language.ID) bool {
	found := sync.OnceValue(func() detect.Set {
		// A nested go.mod or pubspec counts; a loose source with no marker does not, unlike install.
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

func presentIn(root string) func(string) bool {
	return func(path string) bool {
		if !fs.ValidPath(path) {
			return false
		}
		stat, err := os.Lstat(filepath.Join(root, path))
		if err != nil {
			return errors.Is(err, fs.ErrPermission)
		}
		// The commit takes a link itself, never its target; a directory or a submodule may carry
		// a source extension and is never a file to read.
		return stat.Mode().IsRegular()
	}
}
