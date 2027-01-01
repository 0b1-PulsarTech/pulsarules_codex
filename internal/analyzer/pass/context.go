package pass

import (
	"slices"
	"sync"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

type FileChange struct {
	Path                                                            string
	Extension                                                       string
	IsTest, Generated, GeneratedHeader, HeaderRead, Staged, Deleted bool
}

type Rename struct {
	OldPath string
	NewPath string
	Score   int
}

type Origin int

const (
	OriginCLI Origin = iota
	OriginHook
)

type GitCommitEntry struct {
	Subject string
}

type Module struct {
	Path string
	Err  error
}

type repoView struct {
	units *syntax.Cache
	once  sync.Once
}

type Context struct {
	ProjectDir            string
	Modules               ModuleScope
	Origin                Origin
	ChangedFiles, Outside []FileChange
	StagedRenames         []Rename
	CommitMsg             string
	GitHistory            []GitCommitEntry
	Config                *AnalysisConfig
	TestClassifier        testfile.Classifier
	Syntax                *syntax.Cache
	RepoSyntax            func() *syntax.Cache
	PathSyntax            func(paths []string) *syntax.Cache
	Sources               source.Provider
	Probe                 source.Provider
	Workspace             source.Provider
	Skips                 source.SkipSet
	Staged                map[string][]byte
	NotRun                finding.NotRun
	Gaps                  finding.Gaps
	Unread                finding.Unread
	Waived                finding.Waived
	Now                   time.Time
	HasLanguage           func(language.ID) bool
	repo                  repoView
	goPackages            *gomod.Index
	goPackagesOnce        sync.Once
	module                Module
	moduleOnce            sync.Once
}

func (ctx *Context) GoPackages() *gomod.Index {
	ctx.goPackagesOnce.Do(func() { ctx.goPackages = gomod.NewIndex(ctx.Sources) })
	return ctx.goPackages
}

func (ctx *Context) GoModule() Module {
	// Lazy: go.mod is read only when arch or the Go syntax provider asks for it.
	ctx.moduleOnce.Do(func() {
		if ctx.ProjectDir == "" {
			return
		}
		path, err := ModulePath(ctx.ProjectDir)
		ctx.module = Module{Path: path, Err: err}
	})
	return ctx.module
}

type AnalysisConfig struct {
	Analyzers        map[string]AnalyzerConfig
	IncludeGenerated bool
	TestGlobs        []string
	Overrides        []Override
	Delegated        []DelegatedCommand
}

func (cfg *AnalysisConfig) Enabled(analyzerID string) bool {
	// An analyzer nobody listed runs; listing it is how it gets turned off.
	if cfg == nil {
		return true
	}
	listed, ok := cfg.Analyzers[analyzerID]
	return !ok || listed.Enabled
}

type Override struct {
	Files     glob.Set
	Analyzers map[string]OverrideConfig
}

func NewOverride(files []string, analyzers map[string]OverrideConfig) Override {
	return Override{Files: glob.CompileSet(files), Analyzers: analyzers}
}

func (override Override) Covers(path string) bool {
	// A scoped override never claims a finding that has no file.
	if !override.Files.IsOpen() && path == "" {
		return false
	}
	return override.Files.Match(path)
}

type OverrideConfig struct {
	Enabled  *bool
	Severity string
	Params   map[string]any
	Reason   string
}

type DelegatedCommand struct {
	ID, Dir, Format, Rule string
	Run                   []string
	Exits                 []int
	MinSeverity           string
	Trust                 CommandTrust
	TrustFault            string
}

type AnalyzerConfig struct {
	Enabled bool
	Params  map[string]any
}

func (ctx *Context) Applies(langs ...language.ID) bool {
	// An unknown project (no probe) never hides a tool.
	if ctx.HasLanguage == nil || len(langs) == 0 {
		return true
	}
	return slices.ContainsFunc(langs, ctx.HasLanguage)
}
