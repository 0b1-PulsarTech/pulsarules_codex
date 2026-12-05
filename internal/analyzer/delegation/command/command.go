package command

import (
	"os/exec"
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

	ruffID = "ruff"

	tscFormat = "tsc-text"
	tsgoID    = "tsgo"

	commandTimeout = 5 * time.Minute

	MaxOutputBytes = 32 << 20
)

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
	defaults := slices.DeleteFunc(
		builtinEntries(ctx.Config, ctx.ChangedFiles, listed),
		func(entry pass.DelegatedCommand) bool {
			_, err := exec.LookPath(entry.Run[0])
			return err != nil
		},
	)
	entries := slices.Concat(ctx.Config.Delegated, defaults)
	if len(entries) == 0 {
		return nil
	}
	var findings []finding.Finding
	for _, entry := range entries {
		findings = append(findings, analyzer.runEntry(ctx.ProjectDir, listed(), entry)...)
	}
	return findings
}

func builtinEntries(
	cfg *pass.AnalysisConfig, changed []pass.FileChange, listed func() listing,
) []pass.DelegatedCommand {
	// Like golangci-lint for Go: on by default, silent when the tool is absent.
	if cfg == nil {
		return nil
	}
	return slices.Concat(ruffEntries(cfg, changed), tsgoEntries(cfg, changed, listed))
}

func hasChanged(changed []pass.FileChange, extensions ...string) bool {
	return slices.ContainsFunc(changed, func(file pass.FileChange) bool {
		return slices.Contains(extensions, file.Extension) && !file.Deleted
	})
}

func hasFormat(cfg *pass.AnalysisConfig, format string) bool {
	return slices.ContainsFunc(cfg.Delegated, func(entry pass.DelegatedCommand) bool {
		return entry.Format == format
	})
}

func ruffEntries(cfg *pass.AnalysisConfig, changed []pass.FileChange) []pass.DelegatedCommand {
	const ruffFormat = "ruff-check-json"
	if !cfg.Enabled(ruffID) || !hasChanged(changed, ".py") || hasFormat(cfg, ruffFormat) {
		return nil
	}
	return []pass.DelegatedCommand{{
		ID: ruffID, Format: ruffFormat, Run: []string{ruffID, "check", "--output-format=json", "."},
	}}
}

func tsgoEntries(
	cfg *pass.AnalysisConfig, changed []pass.FileChange, listed func() listing,
) []pass.DelegatedCommand {
	if !cfg.Enabled(tsgoID) || !hasChanged(changed, language.Extensions(language.TypeScript)...) {
		return nil
	}
	var entries []pass.DelegatedCommand
	for file := range listed() {
		dir, name := path.Split(file)
		dir = strings.TrimSuffix(dir, "/")
		if name != "tsconfig.json" || isSvelteDir(listed(), dir) || isTypeChecked(cfg, dir) {
			continue
		}
		entries = append(entries, pass.DelegatedCommand{
			ID: tsgoID, Dir: dir, Format: tscFormat,
			Run: []string{tsgoID, "--noEmit", "--pretty", "false"},
		})
	}
	slices.SortFunc(entries, func(left, right pass.DelegatedCommand) int {
		return strings.Compare(left.Dir, right.Dir)
	})
	return entries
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

func isTypeChecked(cfg *pass.AnalysisConfig, dir string) bool {
	return slices.ContainsFunc(cfg.Delegated, func(entry pass.DelegatedCommand) bool {
		return entry.Format == tscFormat && path.Clean("/"+entry.Dir) == path.Clean("/"+dir)
	})
}

func DefaultIDs() []string {
	return []string{ruffID, tsgoID}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID}
}
