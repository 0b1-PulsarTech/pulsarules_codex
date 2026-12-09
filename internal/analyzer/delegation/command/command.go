package command

import (
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const (
	ID = "delegated-command"

	commandTimeout = 5 * time.Minute

	MaxOutputBytes = 32 << 20
)

type builtinScope string

const (
	scopeRoot builtinScope = "root"
	scopeDir  builtinScope = "dir"
)

type builtin struct {
	id         string
	lang       language.ID
	format     string
	run        []string
	scope      builtinScope
	marker     string
	skipSvelte bool
}

func builtins() []builtin {
	return []builtin{
		{
			id: "ruff", lang: language.Python, format: "ruff-check-json",
			run:   []string{"ruff", "check", "--output-format=json", "."},
			scope: scopeRoot,
		},
		{
			id: "tsgo", lang: language.TypeScript, format: "tsc-text",
			run:   []string{"tsgo", "--noEmit", "--pretty", "false"},
			scope: scopeDir, marker: "tsconfig.json", skipSvelte: true,
		},
	}
}

type Analyzer struct {
	index *knowledge.Index
}

func NewAnalyzer(index *knowledge.Index) *Analyzer {
	return &Analyzer{index: index}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.Config == nil {
		return nil
	}
	listed := sync.OnceValue(func() listing { return listingOf(ctx.Sources) })
	entries := slices.Concat(
		ctx.Config.Delegated, builtinEntries(ctx.Config, ctx.ChangedFiles, listed, ctx.Applies),
	)
	var findings []finding.Finding
	for _, entry := range entries {
		if reason, absent := analyzer.missingTool(ctx.ProjectDir, entry); absent {
			ctx.NotRun.Report(entry.ID, reason)
			continue
		}
		ran := analyzer.runEntry(ctx.ProjectDir, listed(), entry)
		findings = append(findings, stampTool(entry.ID, ran)...)
	}
	return findings
}

func builtinEntries(
	cfg *pass.AnalysisConfig, changed []pass.FileChange, listed func() listing,
	applies func(...language.ID) bool,
) []pass.DelegatedCommand {
	// Like golangci-lint for Go: on by default, reported as not run when the tool is absent.
	if cfg == nil {
		return nil
	}
	var all []pass.DelegatedCommand
	for _, row := range builtins() {
		if applies != nil && !applies(row.lang) {
			continue
		}
		all = append(all, row.entries(cfg, changed, listed)...)
	}
	return all
}

func (row builtin) entries(
	cfg *pass.AnalysisConfig, changed []pass.FileChange, listed func() listing,
) []pass.DelegatedCommand {
	if !cfg.Enabled(row.id) || !hasChanged(changed, language.Extensions(row.lang)...) {
		return nil
	}
	if row.scope == scopeRoot {
		if hasConfigured(cfg, row.format, func(string) bool { return true }) {
			return nil
		}
		return []pass.DelegatedCommand{row.command("")}
	}
	var found []pass.DelegatedCommand
	for file := range listed() {
		dir, name := path.Split(file)
		dir = strings.TrimSuffix(dir, "/")
		sameDir := func(other string) bool { return path.Clean("/"+other) == path.Clean("/"+dir) }
		if name != row.marker || row.skipSvelte && isSvelteDir(listed(), dir) ||
			hasConfigured(cfg, row.format, sameDir) {
			continue
		}
		found = append(found, row.command(dir))
	}
	slices.SortFunc(found, func(left, right pass.DelegatedCommand) int {
		return strings.Compare(left.Dir, right.Dir)
	})
	return found
}

func (row builtin) command(dir string) pass.DelegatedCommand {
	return pass.DelegatedCommand{
		ID:     row.id,
		Dir:    dir,
		Format: row.format,
		Run:    slices.Clone(row.run),
	}
}

func hasChanged(changed []pass.FileChange, extensions ...string) bool {
	return slices.ContainsFunc(changed, func(file pass.FileChange) bool {
		return slices.Contains(extensions, file.Extension) && !file.Deleted
	})
}

func hasConfigured(cfg *pass.AnalysisConfig, format string, inDir func(string) bool) bool {
	return slices.ContainsFunc(cfg.Delegated, func(entry pass.DelegatedCommand) bool {
		return entry.Format == format && inDir(entry.Dir)
	})
}

func isSvelteDir(listed listing, dir string) bool {
	// tsgo cannot read .svelte files, so svelte-check is the checker there.
	for _, name := range []string{"svelte.config.js", "svelte.config.ts"} {
		if _, found := listed[path.Join(dir, name)]; found {
			return true
		}
	}
	prefix := dir + "/"
	// SvelteKit 3 may have no svelte.config, so a component under the dir decides it.
	for file := range listed {
		if strings.HasSuffix(file, ".svelte") && (dir == "" || strings.HasPrefix(file, prefix)) {
			return true
		}
	}
	return false
}

func DefaultIDs() []string {
	rows := builtins()
	ids := make([]string, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.id)
	}
	return ids
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Summary: "a delegated lint command", Severity: "from the tool"}
}
