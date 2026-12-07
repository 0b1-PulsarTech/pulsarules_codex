//go:build unix

package command

import (
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func pythonContext(t *testing.T) *pass.Context {
	t.Helper()

	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve root: %v", err)
	}
	if err = os.WriteFile(filepath.Join(root, "a.py"), []byte("x = 1\n"), 0o600); err != nil {
		t.Fatalf("write python file: %v", err)
	}
	return &pass.Context{
		ProjectDir:   root,
		Config:       &pass.AnalysisConfig{},
		ChangedFiles: []pass.FileChange{{Path: "a.py", Extension: ".py"}},
		Sources:      source.NewFSProvider(os.DirFS(root), root, source.SkipSet{}),
	}
}

func binDir(t *testing.T, tools ...string) string {
	t.Helper()

	dir := t.TempDir()
	for _, name := range tools {
		syscall.ForkLock.Lock()
		err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nprintf '[]'\n"), 0o700)
		syscall.ForkLock.Unlock()
		if err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	return dir
}

func TestAnalyze_BuiltinToolStatus(t *testing.T) {
	testCases := []struct {
		name  string
		tools []string
		want  []finding.Unavailable
	}{
		{
			name: "absent tool is reported, not skipped silently",
			want: []finding.Unavailable{{Analyzer: "ruff", Reason: "binary not found"}},
		},
		{name: "present tool is unchanged", tools: []string{"ruff"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", binDir(t, testCase.tools...))
			ctx := pythonContext(t)
			if got := NewAnalyzer(nil).Analyze(ctx); len(got) != 0 {
				t.Fatalf("findings = %+v, want none", got)
			}
			if got := ctx.NotRun.Items(); !slices.Equal(got, testCase.want) {
				t.Errorf("NotRun = %v, want %v", got, testCase.want)
			}
		})
	}
}
