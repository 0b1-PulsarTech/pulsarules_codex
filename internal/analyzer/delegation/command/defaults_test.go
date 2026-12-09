//go:build unix

package command

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestBuiltinEntries(t *testing.T) {
	t.Parallel()

	own := pass.DelegatedCommand{ID: "py", Format: "ruff-check-json", Run: []string{"ruff"}}
	pending := own
	pending.Trust = pass.TrustPending
	off := map[string]pass.AnalyzerConfig{"ruff": {Enabled: false}}
	python := []pass.FileChange{{Path: "app/a.py", Extension: ".py"}}
	removed := []pass.FileChange{{Path: "app/a.py", Extension: ".py", Deleted: true}}
	testCases := []struct {
		name    string
		config  *pass.AnalysisConfig
		changed []pass.FileChange
		want    []string
	}{
		{"python file listed", &pass.AnalysisConfig{}, python, []string{"ruff"}},
		{"no python file", &pass.AnalysisConfig{}, []pass.FileChange{{Extension: ".go"}}, nil},
		{"only a deleted python file", &pass.AnalysisConfig{}, removed, nil},
		{"no files", &pass.AnalysisConfig{}, nil, nil},
		{"nil config", nil, python, nil},
		{
			"own ruff entry wins",
			&pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{own}}, python, nil,
		},
		{
			"a pending own entry leaves the builtin running",
			&pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{pending}}, python,
			[]string{"ruff"},
		},
		{"switched off", &pass.AnalysisConfig{Analyzers: off}, python, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, entry := range builtinEntries(testCase.config, testCase.changed, noFiles, nil) {
				got = append(got, entry.ID)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_RealRuffByDefault(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("ruff"); err != nil {
		t.Skip("ruff is not on PATH")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("resolve root: %v", err)
	}
	if err = os.WriteFile(filepath.Join(root, "a.py"), []byte("import os\n"), 0o600); err != nil {
		t.Fatalf("write python file: %v", err)
	}
	ctx := &pass.Context{
		ProjectDir:   root,
		Config:       &pass.AnalysisConfig{},
		ChangedFiles: []pass.FileChange{{Path: "a.py", Extension: ".py"}},
		Sources:      source.NewFSProvider(os.DirFS(root), root, source.SkipSet{}),
	}
	got := NewAnalyzer(nil).Analyze(ctx)
	if len(got) != 1 || got[0].AnalyzerID != "ruff/f401" || got[0].File != "a.py" {
		t.Fatalf("got %+v, want one ruff/f401 finding on a.py", got)
	}
}
