package governance

import (
	"log/slog"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/discovery"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func populateASTCache(changedFiles []pass.FileChange, provider source.Provider) *astcache.Cache {
	if len(changedFiles) == 0 {
		return nil
	}
	cache := astcache.New()
	// A _test.go file is parsed too: time-discipline polices clocks in tests.
	for _, fc := range changedFiles {
		if fc.Extension != ".go" {
			continue
		}
		src, ok := provider.Read(fc.Path)
		if !ok {
			continue
		}
		if _, err := cache.Parse(fc.Path, src); err != nil {
			continue
		}
	}
	return cache
}

func fingerprintLanguages() []language.ID {
	return []language.ID{
		language.Go, language.Python, language.TypeScript, language.JavaScript, language.Svelte,
		language.Dart,
	}
}

func (sess *Session) repoPassBudget() time.Duration {
	const defaultBudget = 2 * time.Second
	if sess.repoBudget != 0 {
		return sess.repoBudget
	}
	return defaultBudget
}

func (sess *Session) repoFiles(ctx *pass.Context) []pass.FileChange {
	changed := map[string]bool{}
	for _, file := range ctx.ChangedFiles {
		changed[file.Path] = true
	}
	// Changed files are summarised by ctx.Syntax already; tests, generated files and languages
	// with no fingerprints stay out, so no parse is spent on them.
	return slices.DeleteFunc(
		discovery.Walk(ctx.Sources, sess.classifier),
		func(file pass.FileChange) bool {
			lang := language.ForExtension(language.Extension(file.Path)).ID
			if file.IsTest || changed[file.Path] || ctx.Skips.SkipsPath(file.Path) ||
				!slices.Contains(fingerprintLanguages(), lang) {
				return true
			}
			src, ok := ctx.Sources.Read(file.Path)
			return !ok || lexer.IsGeneratedSource(src)
		},
	)
}

func (sess *Session) wholeRepo(ctx *pass.Context) func() *syntax.Cache {
	return func() *syntax.Cache {
		var goFiles, others []pass.FileChange
		for _, file := range sess.repoFiles(ctx) {
			if file.Extension == ".go" {
				goFiles = append(goFiles, file)
				continue
			}
			others = append(others, file)
		}
		corpus := func(files []pass.FileChange) syntax.Corpus {
			return syntax.Corpus{
				Root:    ctx.ProjectDir,
				Sources: changedSources(files),
				Read:    ctx.Sources.Read,
				Module:  func() string { return ctx.GoModule().Path },
			}
		}
		providers := sess.providers(populateASTCache(goFiles, ctx.Sources))
		return syntax.Join(
			ctx.Syntax,
			syntax.NewCache(providers, corpus(goFiles)),
			syntax.NewBoundedCache(providers, corpus(others), sess.repoPassBudget()),
		)
	}
}

func changedSources(files []pass.FileChange) []syntax.Source {
	sources := make([]syntax.Source, len(files))
	for idx, file := range files {
		sources[idx] = syntax.Source{Path: file.Path, IsTest: file.IsTest}
	}
	return sources
}

func (sess *Session) stagedRenames() []pass.Rename {
	const renameProbeScore = 1
	// Low so a partial rename still reaches move-purity, which judges it against its own
	// minimum instead of git's detector dropping it first.
	// A merge stages the whole branch; its own commits were judged when they were made.
	merging, err := sess.repo.IsMerging()
	if err != nil {
		sess.logger.Warn("merge state unavailable", slog.Any("error", err))
		return nil
	}
	if merging {
		return nil
	}
	renames, err := sess.repo.StagedRenames(renameProbeScore)
	if err != nil {
		sess.logger.Warn("staged renames unavailable", slog.Any("error", err))
		return nil
	}
	return discovery.FromRenames(renames)
}

func configFinding(err error) finding.Finding {
	return config.Finding(projectfile.Name, err.Error(), "fix the test globs")
}
