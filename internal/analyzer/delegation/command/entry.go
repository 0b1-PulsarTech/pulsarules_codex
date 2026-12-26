package command

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/ruffprofile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/tools"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type entryTarget struct {
	policy
	dir string
}

func (analyzer *Analyzer) checkEntry(
	root string, entry pass.DelegatedCommand,
) (entryTarget, error) {
	if len(entry.Run) == 0 {
		return entryTarget{}, errors.New("run is empty")
	}
	kind, known := formats()[entry.Format]
	if !known {
		return entryTarget{}, fmt.Errorf("unknown format %q", entry.Format)
	}
	dir, err := resolveDir(root, entry.Dir)
	if err != nil {
		return entryTarget{}, err
	}
	if entry.Rule != "" && analyzer.index != nil && !analyzer.index.RuleExists(entry.Rule) {
		return entryTarget{}, fmt.Errorf("rule %q is not in the knowledge index", entry.Rule)
	}
	if err = finding.ValidateSeverityName(entry.MinSeverity); err != nil {
		return entryTarget{}, fmt.Errorf("min_severity: %w", err)
	}
	floor, _ := finding.ParseSeverity(entry.MinSeverity)
	exits := kind.reportingExits
	if len(entry.Exits) > 0 {
		exits = entry.Exits
	}
	return entryTarget{kind: kind, exits: exits, floor: floor, dir: dir}, nil
}

func resolveDir(root, name string) (string, error) {
	if name == "" {
		return root, nil
	}
	if !filepath.IsLocal(name) {
		return "", fmt.Errorf("dir %q must stay inside the project", name)
	}
	dir, err := filepath.EvalSymlinks(filepath.Join(root, name))
	if err != nil || !isDir(dir) {
		return "", fmt.Errorf("dir %q is not a directory", name)
	}
	if rel, relErr := filepath.Rel(root, dir); relErr != nil || !filepath.IsLocal(rel) {
		return "", fmt.Errorf("dir %q resolves outside the project", name)
	}
	return dir, nil
}

func isDir(path string) bool {
	stat, err := os.Stat(path)
	return err == nil && stat.IsDir()
}

func (analyzer *Analyzer) missingTool(root string, entry pass.DelegatedCommand) (string, bool) {
	// A broken entry is reported by runEntry as a config finding, which outranks a missing tool.
	target, err := analyzer.checkEntry(root, entry)
	if err != nil {
		return "", false
	}
	name := entry.Run[0]
	if _, err = exec.LookPath(resolveInDir(target.dir, name)); err == nil {
		return "", false
	}
	if name == entry.ID {
		return "binary not found", true
	}
	return "binary not found: " + name, true
}

func Tools() []tools.Tool {
	rows := builtins()
	known := make([]tools.Tool, 0, len(rows))
	for _, row := range rows {
		known = append(known, tools.Tool{
			Name: row.run[0], Analyzer: row.id, Languages: []language.ID{row.lang},
		})
	}
	return known
}

func WholeRepoIDs(
	cfg *pass.AnalysisConfig, sources source.Provider, applies func(...language.ID) bool,
) []string {
	if cfg == nil || !cfg.Enabled(ID) {
		return nil
	}
	listed := listingOf(sources)
	// A whole repository run counts every listed file as changed.
	changed := make([]pass.FileChange, 0, len(listed))
	for file := range listed {
		changed = append(changed, pass.FileChange{Path: file, Extension: language.Extension(file)})
	}
	entries := slices.Concat(cfg.Delegated, builtinEntries(
		cfg, changed, func() listing { return listed }, applies,
	))
	ids := make([]string, 0, len(entries))
	for _, entry := range entries {
		ids = append(ids, entry.ID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}

func resolveInDir(dir, name string) string {
	if filepath.Base(name) != name && !filepath.IsAbs(name) {
		return filepath.Join(dir, name)
	}
	return name
}

func withRuffProfile(
	root string, listed listing, entry pass.DelegatedCommand,
) pass.DelegatedCommand {
	row := builtins()[0]
	if entry.ID != row.id || !slices.Equal(entry.Run, row.run) || listed == nil {
		return entry
	}
	extra := ruffprofile.Args(root, maps.Keys(listed))
	entry.Run = slices.Insert(slices.Clone(entry.Run), len(entry.Run)-1, extra...)
	return entry
}
