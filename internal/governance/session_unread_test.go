package governance

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type brokenDart struct{}

func (brokenDart) Languages() []language.ID { return []language.ID{language.Dart} }

func (brokenDart) Summarize(
	context.Context, syntax.Corpus,
) (map[string]*syntax.File, error) {
	return nil, errors.New("dart helper run: signal: killed")
}

func unreadSession(t *testing.T, cfg *config.GovernanceConfig) *Session {
	t.Helper()

	dir := t.TempDir()
	vcstest.Init(t, dir)
	if err := os.WriteFile(
		filepath.Join(dir, "a.dart"),
		[]byte("int a = 1;\n"),
		0o600,
	); err != nil {
		t.Fatalf("write: %v", err)
	}
	repo, err := vcs.Open(dir)
	if err != nil {
		t.Fatalf("vcs.Open: %v", err)
	}
	sess := NewSession(repo, nil, testCatalog(t), cfg)
	sess.providers = func() []syntax.Provider { return []syntax.Provider{brokenDart{}} }
	return sess
}

func TestSession_Analyze_UnreadIsAGap(t *testing.T) {
	t.Parallel()

	syntaxOff := config.Defaults()
	syntaxOff.Analyzers = map[string]pass.AnalyzerConfig{"dart-syntax": {Enabled: false}}
	want := []string{"1 dart files could not be read: dart helper run: signal: killed"}

	testCases := []struct {
		name string
		cfg  *config.GovernanceConfig
		req  Request
	}{
		{name: "whole tree, syntax rule on", req: Request{Files: FileSetAll}},
		{name: "whole tree, syntax rule off", cfg: syntaxOff, req: Request{Files: FileSetAll}},
		{
			name: "changed files, syntax rule off", cfg: syntaxOff,
			req: Request{Scope: ScopeChanged},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			report := unreadSession(t, testCase.cfg).Analyze(testCase.req)
			if !slices.Equal(report.Gaps, want) {
				t.Errorf("Gaps = %q, want %q", report.Gaps, want)
			}
		})
	}
}
