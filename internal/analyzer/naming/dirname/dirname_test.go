package dirname

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func contextOf(tree []string, changed []string, params pass.ParamSet) *pass.Context {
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
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func scope() pass.ParamSet {
	return pass.ParamSet{"include": []any{"packages/**", "web/src/**"}}
}

func with(extra pass.ParamSet) pass.ParamSet {
	merged := pass.ParamSet{}
	maps.Copy(merged, scope())
	maps.Copy(merged, extra)
	return merged
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	runCases(t, []testCase{
		{
			name:    "one lowercase word",
			tree:    []string{"packages/core/lib/src/a.dart"},
			changed: []string{"packages/core/lib/src/a.dart"},
			params:  scope(),
		},
		{
			name:    "snake case directory",
			tree:    []string{"packages/core/lib/src/load_alerts/a.dart"},
			changed: []string{"packages/core/lib/src/load_alerts/a.dart"},
			params:  scope(),
			want: []string{
				"packages/core/lib/src/load_alerts:0: directory name \"load_alerts\" is not a single lowercase word",
			},
		},
		{
			name:    "uppercase and dash",
			tree:    []string{"packages/Core/x.dart", "packages/a-b/x.dart"},
			changed: []string{"packages/Core/x.dart", "packages/a-b/x.dart"},
			params:  scope(),
			want: []string{
				"packages/Core:0: directory name \"Core\" is not a single lowercase word",
				"packages/a-b:0: directory name \"a-b\" is not a single lowercase word",
			},
		},
		{
			name: "reported once per directory",
			tree: []string{
				"packages/a_b/x.dart",
				"packages/a_b/y.dart",
				"packages/a_b/c/z.dart",
			},
			changed: []string{
				"packages/a_b/x.dart",
				"packages/a_b/y.dart",
				"packages/a_b/c/z.dart",
			},
			params: scope(),
			want: []string{
				"packages/a_b:0: directory name \"a_b\" is not a single lowercase word",
			},
		},
		{
			name:    "no include is idle",
			tree:    []string{"packages/a_b/x.dart"},
			changed: []string{"packages/a_b/x.dart"},
		},
		{
			name:    "outside the include",
			tree:    []string{"docs/my_notes/x.md"},
			changed: []string{"docs/my_notes/x.md"},
			params:  scope(),
		},
		{
			name:    "sveltekit route segment is exempt",
			tree:    []string{"web/src/routes/recuperar_senha/+page.svelte"},
			changed: []string{"web/src/routes/recuperar_senha/+page.svelte"},
			params:  with(pass.ParamSet{"exempt": []any{"web/src/routes/**"}}),
		},
	})
}

func TestAnalyze_Mirror(t *testing.T) {
	t.Parallel()

	runCases(t, []testCase{
		{
			name: "mirrored test directory of an existing source",
			tree: []string{
				"packages/core/lib/src/shell/load_alerts.dart",
				"packages/core/test/shell/load_alerts/part_test.dart",
			},
			changed: []string{"packages/core/test/shell/load_alerts/part_test.dart"},
			params:  scope(),
		},
		{
			name:    "snake test directory with no source",
			tree:    []string{"packages/core/test/shell/load_alerts/part_test.dart"},
			changed: []string{"packages/core/test/shell/load_alerts/part_test.dart"},
			params:  scope(),
			want: []string{
				"packages/core/test/shell/load_alerts:0: directory name \"load_alerts\" is not a single lowercase word",
			},
		},
		{
			name: "mirror allowance is for test trees only",
			tree: []string{
				"packages/core/lib/src/load_alerts.dart",
				"packages/core/lib/src/load_alerts/a.dart",
			},
			changed: []string{"packages/core/lib/src/load_alerts/a.dart"},
			params:  scope(),
			want: []string{
				"packages/core/lib/src/load_alerts:0: directory name \"load_alerts\" is not a single lowercase word",
			},
		},
		{
			name:    "custom pattern allows snake case",
			tree:    []string{"packages/a_b/x.dart"},
			changed: []string{"packages/a_b/x.dart"},
			params:  with(pass.ParamSet{"pattern": `^[a-z][a-z0-9_]*$`}),
		},
		{
			name:    "deleted files are not judged",
			tree:    nil,
			changed: []string{"packages/a_b/x.dart"},
			params:  scope(),
		},
		{
			name:    "invalid pattern is reported",
			tree:    []string{"packages/a/x.dart"},
			changed: []string{"packages/a/x.dart"},
			params:  with(pass.ParamSet{"pattern": `[`}),
			want: []string{
				".pulsarules.yaml:0: invalid pattern \"[\": error parsing regexp: missing closing ]: `[`",
			},
		},
	})
}
