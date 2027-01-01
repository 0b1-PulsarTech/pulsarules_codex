package governance

import (
	"log/slog"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/emoji"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/discovery"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/generated"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Session struct {
	repo        Repository
	index       *knowledge.Index
	catalog     *emoji.Catalog
	cfgAnalysis *pass.AnalysisConfig
	skips       source.SkipSet
	gitSkips    source.SkipSet
	logger      *slog.Logger
	providers   providerFactory
	classifier  testfile.Classifier
	seed        []finding.Finding
	repoBudget  time.Duration
	installed   func(id string) bool
	linter      golangcilint.Selection
}

func NewSession(
	repo Repository,
	index *knowledge.Index,
	catalog *emoji.Catalog,
	cfg *config.GovernanceConfig,
) *Session {
	if cfg == nil {
		cfg = config.Defaults()
	}
	walkSkips, gitSkips := projectfacts.SkipSets(cfg.SkipDirs)
	sess := &Session{
		repo:        repo,
		index:       index,
		catalog:     catalog,
		cfgAnalysis: cfg.Analysis(),
		skips:       walkSkips,
		gitSkips:    gitSkips,
		logger:      slog.Default(),
		providers:   defaultProviders,
	}
	classifier, err := testfile.New(sess.cfgAnalysis.TestGlobs)
	if err != nil {
		sess.seed = []finding.Finding{configFinding(err)}
		classifier = testfile.Defaults()
	}
	sess.classifier = classifier
	return sess
}

func (sess *Session) Analyze(req Request) findings.Report {
	ctx := sess.load(req)
	detector := generated.NewDetector(ctx.Probe)
	detector.Mark(ctx.ChangedFiles)

	deps := registry.Deps{
		Index:   sess.index,
		Repo:    sess.repo,
		Emoji:   sess.catalog,
		History: req.Range,
		Linter:  sess.linterFor(req.Scope),

		IsInstalled: sess.installed,
	}
	analyzers := editedAnalyzers(
		moduleAnalyzers(registry.Analyzers(deps, maxGateFor(req)), req.Modules), req.Files,
	)
	pipe := newPipeline(sess.cfgAnalysis, analyzers, sess.transforms())
	all := pipe.run(ctx, slices.Clone(sess.seed))
	reported := keepReported(slices.Clone(all), req)

	report := findings.Report{
		Findings: reported,
		NotRun:   ctx.NotRun.Items(),
		Waived:   ctx.Waived.Count(),
		Gaps: slices.Concat(
			req.Gaps,
			ctx.Gaps.Items(),
			findings.Unread(ctx.Syntax),
			ctx.Unread.Items(),
		),
		Staged: ctx.Staged,
		Syntax: ctx.Syntax,
		Judged: pipe.judged(ctx, all),
	}
	if sess.cfgAnalysis.IncludeGenerated {
		return report
	}
	report.Findings, report.Suppressed = detector.Split(reported)
	return report
}

func (sess *Session) load(req Request) *pass.Context {
	ctx := &pass.Context{
		CommitMsg:      req.CommitMsg,
		Modules:        req.Modules,
		Origin:         req.Origin,
		Config:         sess.cfgAnalysis,
		GitHistory:     sess.gitHistory(req.CommitMsg),
		Skips:          sess.skips,
		TestClassifier: sess.classifier,
		Now:            time.Now(),
	}
	if sess.repo == nil {
		return ctx
	}
	ctx.ProjectDir = sess.repo.Root()
	ctx.HasLanguage = sess.languageProbe(ctx.ProjectDir)
	ctx.StagedRenames = sess.stagedRenames()
	sess.discover(ctx, req)

	analyzable := slices.DeleteFunc(
		slices.Clone(ctx.ChangedFiles),
		func(file pass.FileChange) bool { return ctx.Skips.SkipsPath(file.Path) },
	)
	if len(analyzable) > 0 && ctx.Sources != nil {
		ctx.Syntax = syntax.NewCache(
			sess.providers(),
			syntax.Corpus{
				Root:    ctx.ProjectDir,
				Sources: changedSources(analyzable),
				Read:    ctx.Sources.Read,
				Module:  func() string { return ctx.GoModule().Path },
				Neighbours: func(dir string) []string {
					return ctx.GoPackages().Paths(dir)
				},
			},
		)
	}
	if req.Files != FileSetAll && req.Files != FileSetEdited && ctx.Sources != nil {
		ctx.RepoSyntax = sess.wholeRepo(ctx)
	}
	if ctx.Sources != nil {
		ctx.PathSyntax = sess.pathSyntax(ctx)
	}
	return ctx
}

func (sess *Session) discover(ctx *pass.Context, req Request) {
	if req.Files == FileSetAll {
		sess.attachSources(ctx)
		ctx.ChangedFiles = discovery.Walk(ctx.Sources, sess.classifier)
		// The range narrows --all-files: it names the files a history run reports on.
		if changes, ranged := sess.rangeChanges(req); ranged {
			ctx.ChangedFiles = keepInRange(ctx.ChangedFiles, changes)
		}
		return
	}

	ctx.ChangedFiles, ctx.Staged = sess.changedFiles(ctx, req)
	// Commit scope only analyzes changed files; whole-tree analyzers on other scopes need Sources.
	if len(ctx.ChangedFiles) > 0 || req.Scope != ScopeCommit {
		sess.attachSources(ctx)
	}
}
