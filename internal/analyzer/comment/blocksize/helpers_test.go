package blocksize

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func contextFor(dir string, config *pass.AnalysisConfig, paths ...string) *pass.Context {
	provider := source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs()))
	sources := make([]syntax.Source, 0, len(paths))
	changed := make([]pass.FileChange, 0, len(paths))
	for _, path := range paths {
		sources = append(sources, syntax.Source{Path: path})
		changed = append(changed, pass.FileChange{Path: path, Extension: language.Extension(path)})
	}
	return &pass.Context{
		ProjectDir: dir,
		Config:     config,
		Sources:    provider,
		Syntax: syntax.NewCache(
			nil, syntax.Corpus{Root: dir, Sources: sources, Read: provider.Read},
		),
		ChangedFiles: changed,
	}
}

func analyzeFile(
	t *testing.T, path, content string, config *pass.AnalysisConfig,
) []finding.Finding {
	t.Helper()

	dir := t.TempDir()
	full := filepath.Join(dir, path)
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write fixture: %v", err)
	}
	return NewAnalyzer().Analyze(contextFor(dir, config, path))
}
