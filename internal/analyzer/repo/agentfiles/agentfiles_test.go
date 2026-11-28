package agentfiles

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type listerStub struct {
	files []string
	err   error
	side  vcs.Side
}

func (stub *listerStub) Files(side vcs.Side, _ string) ([]string, error) {
	stub.side = side
	return stub.files, stub.err
}

var _ fileLister = (*listerStub)(nil)

var errStub = errors.New("git unavailable")

func contextWith(params map[string]any) *pass.Context {
	if params == nil {
		return &pass.Context{}
	}
	return &pass.Context{Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}}
}

type analyzeCase struct {
	name      string
	files     []string
	listErr   error
	nilRepo   bool
	params    map[string]any
	wantPaths []string
	wantText  string
}

func analyzeCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "tracked agent files and a template",
			files: []string{
				".claude/settings.json", "CLAUDE.md", "AGENTS.md.tmpl", "main.go",
			},
			wantPaths: []string{".claude/settings.json", "CLAUDE.md"},
		},
		{
			name:   "allow glob clears the finding",
			files:  []string{".claude/settings.json", "CLAUDE.md"},
			params: map[string]any{"allow": []any{".claude/**", "CLAUDE.md"}},
		},
		{
			name:      "allow glob clears only what it matches",
			files:     []string{"knowledge/templates/AGENTS.md", "AGENTS.md"},
			params:    map[string]any{"allow": []any{"knowledge/templates/**"}},
			wantPaths: []string{"AGENTS.md"},
		},
		{
			name:      "extra paths param",
			files:     []string{"tools/ai.yaml", "main.go"},
			params:    map[string]any{"paths": []any{"tools/*.yaml"}},
			wantPaths: []string{"tools/ai.yaml"},
		},
		{
			name:      "invalid allow glob reports a config problem",
			files:     []string{"main.go"},
			params:    map[string]any{"allow": []any{"[bad"}},
			wantPaths: []string{".pulsarules.yaml"},
			wantText:  "invalid allow pattern",
		},
		{
			name:      "unreadable index is an error finding",
			listErr:   errStub,
			wantPaths: []string{"."},
			wantText:  "cannot list the git index: git unavailable",
		},
	}
}

func edgeCases() []analyzeCase {
	return []analyzeCase{
		{
			name:    "no repository error is silent",
			listErr: fmt.Errorf("list: %w", vcs.ErrNoRepository),
		},
		{
			name:    "git not found error is silent",
			listErr: fmt.Errorf("list: %w", vcs.ErrGitNotFound),
		},
		{
			name:      "nested sub AGENTS.md",
			files:     []string{"sub/AGENTS.md"},
			wantPaths: []string{"sub/AGENTS.md"},
		},
		{
			name:  "paths combined with allow",
			files: []string{"tools/ai.yaml", "tools/ok.yaml", "AGENTS.md"},
			params: map[string]any{
				"paths": []any{"tools/*.yaml"}, "allow": []any{"tools/ok.yaml"},
			},
			wantPaths: []string{"tools/ai.yaml", "AGENTS.md"},
		},
		{
			name:      "invalid paths glob reports a config problem",
			files:     []string{"main.go"},
			params:    map[string]any{"paths": []any{"[bad"}},
			wantPaths: []string{".pulsarules.yaml"},
			wantText:  "invalid paths pattern",
		},
		{
			name:      "case variants are flagged",
			files:     []string{"claude.md", ".Claude/a"},
			wantPaths: []string{"claude.md", ".Claude/a"},
		},
		{name: "no repository is silent", nilRepo: true},
		{name: "clean tree", files: []string{"main.go", "README.md"}},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := append(analyzeCases(), edgeCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stub := &listerStub{files: testCase.files, err: testCase.listErr}
			analyzer := NewAnalyzer(stub)
			if testCase.nilRepo {
				analyzer = NewAnalyzer(nil)
			}
			got := analyzer.Analyze(contextWith(testCase.params))
			checkFindings(t, got, testCase)
			if len(testCase.files) > 0 && stub.side != vcs.Staged {
				t.Errorf("listed side = %v, want the index", stub.side)
			}
		})
	}
}

func checkFindings(t *testing.T, got []finding.Finding, testCase analyzeCase) {
	t.Helper()

	if len(got) != len(testCase.wantPaths) {
		t.Fatalf("findings = %+v, want paths %v", got, testCase.wantPaths)
	}
	for idx, want := range testCase.wantPaths {
		if got[idx].File != want || got[idx].Severity != finding.SeverityError {
			t.Errorf("finding %d = %+v, want an error on %q", idx, got[idx], want)
		}
	}
	if testCase.wantText != "" && !strings.Contains(got[0].Message, testCase.wantText) {
		t.Errorf("message = %q, want it to contain %q", got[0].Message, testCase.wantText)
	}
}
