package foreignsource

import (
	"errors"
	"fmt"
	"slices"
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

var (
	_ fileLister = (*listerStub)(nil)

	errStub = errors.New("git unavailable")
)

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
	pyJS := map[string]any{ParamForbidden: []any{"python", "javascript"}}
	return []analyzeCase{
		{name: "idle by default", files: []string{"a.py", "b.js"}},
		{
			name:   "idle with an empty list",
			files:  []string{"a.py"},
			params: map[string]any{ParamForbidden: []any{}},
		},
		{
			name:      "forbidden languages are flagged",
			files:     []string{"a.py", "web/b.js", "c.go", "README.md"},
			params:    pyJS,
			wantPaths: []string{"a.py", "web/b.js"},
			wantText:  "python",
		},
		{
			name:      "extension case is ignored",
			files:     []string{"A.PY"},
			params:    pyJS,
			wantPaths: []string{"A.PY"},
		},
		{
			name:      "language names are case-folded",
			files:     []string{"a.py", "b.mjs", "c.go"},
			params:    map[string]any{ParamForbidden: []any{"Python", "JavaScript"}},
			wantPaths: []string{"a.py", "b.mjs"},
			wantText:  "python source",
		},
		{
			name:      "an extensionless file is not matched",
			files:     []string{"bin/tool", ".py"},
			params:    pyJS,
			wantPaths: []string{".py"},
		},
		{
			name:  "allow glob clears the finding",
			files: []string{"scripts/a.py", "b.py"},
			params: map[string]any{
				ParamForbidden: []any{"python"},
				ParamAllow:     []any{"scripts/**"},
			},
			wantPaths: []string{"b.py"},
		},
		{name: "allowed languages pass", files: []string{"a.go", "b.ts"}, params: pyJS},
	}
}

func failureCases() []analyzeCase {
	pyJS := map[string]any{ParamForbidden: []any{"python", "javascript"}}
	return []analyzeCase{
		{
			name:      "unknown language reports a config problem",
			files:     []string{"a.go"},
			params:    map[string]any{ParamForbidden: []any{"cobol"}},
			wantPaths: []string{".pulsarules.yaml"},
			wantText:  `unknown language "cobol"`,
		},
		{
			name:      "invalid allow glob reports a config problem",
			files:     []string{"a.go"},
			params:    map[string]any{ParamForbidden: []any{"python"}, ParamAllow: []any{"[bad"}},
			wantPaths: []string{".pulsarules.yaml"},
			wantText:  "invalid allow pattern",
		},
		{
			name:      "unreadable index is an error finding",
			listErr:   errStub,
			params:    pyJS,
			wantPaths: []string{"."},
			wantText:  "cannot list the git index: git unavailable",
		},
		{
			name:    "no repository is silent",
			listErr: fmt.Errorf("list: %w", vcs.ErrNoRepository),
			params:  pyJS,
		},
		{
			name:    "git not found is silent",
			listErr: fmt.Errorf("list: %w", vcs.ErrGitNotFound),
			params:  pyJS,
		},
		{name: "nil repo is silent", nilRepo: true, params: pyJS},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := append(analyzeCases(), failureCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stub := &listerStub{files: testCase.files, err: testCase.listErr}
			analyzer := NewAnalyzer(stub)
			if testCase.nilRepo {
				analyzer = NewAnalyzer(nil)
			}
			got := analyzer.Analyze(contextWith(testCase.params))
			paths := make([]string, 0, len(got))
			for _, hit := range got {
				paths = append(paths, hit.File)
				if hit.Severity != finding.SeverityError || hit.AnalyzerID != ID {
					t.Errorf("finding = %+v, want an error from %s", hit, ID)
				}
			}
			if !slices.Equal(paths, testCase.wantPaths) {
				t.Fatalf("paths = %v, want %v", paths, testCase.wantPaths)
			}
			if testCase.wantText != "" && !strings.Contains(got[0].Message, testCase.wantText) {
				t.Errorf("message = %q, want %q in it", got[0].Message, testCase.wantText)
			}
		})
	}
}
