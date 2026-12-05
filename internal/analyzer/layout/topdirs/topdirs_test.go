package topdirs

import (
	"fmt"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func contextOf(tree, changed []string, params pass.ParamSet) *pass.Context {
	contents := fstest.MapFS{}
	for _, path := range tree {
		contents[path] = &fstest.MapFile{Data: []byte("x")}
	}
	changes := make([]pass.FileChange, 0, len(changed))
	for _, path := range changed {
		changes = append(changes, pass.FileChange{Path: path})
	}
	return &pass.Context{
		ChangedFiles: changes,
		Sources:      source.NewFSProvider(contents, "", source.SkipSet{}),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}
}

type testCase struct {
	name    string
	tree    []string
	changed []string
	params  pass.ParamSet
	want    []string
}

func runCases(t *testing.T, testCases []testCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextOf(testCase.tree, testCase.changed, testCase.params)
			found := NewAnalyzer().Analyze(ctx)
			got := make([]string, 0, len(found))
			for _, item := range found {
				got = append(got, fmt.Sprintf("%s:%d: %s", item.File, item.Line, item.Message))
			}
			slices.Sort(got)
			slices.Sort(testCase.want)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func flagged(dir, file string) string {
	return fmt.Sprintf("%s:0: top-level directory %q is not in the allowed set", file, dir)
}

func base() pass.ParamSet {
	return pass.ParamSet{ParamAllowed: []string{"cmd", "internal", "docs"}}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	runCases(t, []testCase{
		{
			name:    "unset allowed is idle",
			tree:    []string{"database/x.sql"},
			changed: []string{"database/x.sql"},
			want:    []string{},
		},
		{
			name:    "disallowed dir is flagged",
			tree:    []string{"database/x.sql", "internal/a.go"},
			changed: []string{"database/x.sql", "internal/a.go"},
			params:  base(),
			want:    []string{flagged("database", "database/x.sql")},
		},
		{
			name:    "allowed dirs pass",
			tree:    []string{"cmd/app/main.go", "docs/a.md"},
			changed: []string{"cmd/app/main.go", "docs/a.md"},
			params:  base(),
			want:    []string{},
		},
		{
			name:    "one finding per dir",
			tree:    []string{"database/a.sql", "database/b.sql", "database/sub/c.sql"},
			changed: []string{"database/b.sql", "database/a.sql", "database/sub/c.sql"},
			params:  base(),
			want:    []string{flagged("database", "database/a.sql")},
		},
	})
}

func TestAnalyzeIgnored(t *testing.T) {
	t.Parallel()

	runCases(t, []testCase{
		{
			name:    "root files are ignored",
			tree:    []string{"README.md", "go.mod"},
			changed: []string{"README.md", "go.mod"},
			params:  base(),
			want:    []string{},
		},
		{
			name:    "dot dirs are ignored",
			tree:    []string{".github/ci.yml", ".claude/x.md"},
			changed: []string{".github/ci.yml", ".claude/x.md"},
			params:  base(),
			want:    []string{},
		},
		{
			name:    "deleted file is not flagged",
			tree:    []string{"internal/a.go"},
			changed: []string{"database/gone.sql"},
			params:  base(),
			want:    []string{},
		},
		{
			name:    "allowed set is case sensitive",
			tree:    []string{"Docs/a.md"},
			changed: []string{"Docs/a.md"},
			params:  base(),
			want:    []string{flagged("Docs", "Docs/a.md")},
		},
		{
			name:    "allowed entry with a slash is a config problem",
			tree:    []string{"internal/a.go"},
			changed: []string{"internal/a.go"},
			params:  pass.ParamSet{ParamAllowed: []string{"internal/x"}},
			want: []string{
				":0: allowed entry \"internal/x\" is not a top-level directory name",
				flagged("internal", "internal/a.go"),
			},
		},
	})
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	if got.ID != ID || !slices.Equal(got.ParamNames(), []string{ParamAllowed}) {
		t.Fatalf("Describe() = %+v, want id %q and params [%s]", got, ID, ParamAllowed)
	}
}
