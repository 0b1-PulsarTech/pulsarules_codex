package testmirror

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type stubProvider map[string]*syntax.File

func (stub stubProvider) Languages() []language.ID {
	return []language.ID{
		language.Dart, language.Go, language.Python,
		language.TypeScript, language.JavaScript, language.Svelte,
	}
}

func (stub stubProvider) Summarize(
	_ context.Context, _ syntax.Corpus,
) (map[string]*syntax.File, error) {
	stamped := make(map[string]*syntax.File, len(stub))
	for path, file := range stub {
		copied := *file
		copied.Caps = needs
		stamped[path] = &copied
	}
	return stamped, nil
}

type fixture struct {
	file      *syntax.File
	isTest    bool
	generated bool
}

func contextOf(tree map[string]fixture, changed []string, params pass.ParamSet) *pass.Context {
	summaries := stubProvider{}
	contents := fstest.MapFS{}
	for path, item := range tree {
		contents[path] = &fstest.MapFile{Data: []byte("x")}
		summaries[path] = item.file
	}
	changes := make([]pass.FileChange, 0, len(changed))
	sources := make([]syntax.Source, 0, len(changed))
	for _, path := range changed {
		item := tree[path]
		changes = append(changes, pass.FileChange{
			Path:      path,
			Extension: filepath.Ext(path),
			IsTest:    item.isTest,
			Generated: item.generated,
		})
		sources = append(sources, syntax.Source{Path: path})
	}
	provider := source.NewFSProvider(contents, "", source.SkipSet{})
	return &pass.Context{
		ChangedFiles: changes,
		Sources:      provider,
		Syntax: syntax.NewCache([]syntax.Provider{summaries}, syntax.Corpus{
			Sources: sources, Read: provider.Read,
		}),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}
}

func logicFixture() fixture { return fixture{file: &syntax.File{}} }

func contractFixture() fixture { return fixture{file: &syntax.File{WithoutLogic: true}} }

type analyzeCase struct {
	name    string
	tree    map[string]fixture
	changed []string
	params  pass.ParamSet
	want    []string
}

func runCases(t *testing.T, testCases []analyzeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextOf(testCase.tree, testCase.changed, testCase.params)
			found := NewAnalyzer().Analyze(ctx)
			got := make([]string, 0, len(found))
			for _, found := range found {
				got = append(got, fmt.Sprintf("%s:%d: %s", found.File, found.Line, found.Message))
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Mirrors(t *testing.T) {
	t.Parallel()

	logic, contract := logicFixture(), contractFixture()
	runCases(t, []analyzeCase{
		{
			name:    "source without a test",
			tree:    map[string]fixture{"packages/p/lib/src/a/b.dart": logic},
			changed: []string{"packages/p/lib/src/a/b.dart"},
			want: []string{
				"packages/p/lib/src/a/b.dart:1: no test at packages/p/test/a/b_test.dart",
			},
		},
		{
			name: "mirrored test exists",
			tree: map[string]fixture{
				"packages/p/lib/src/a/b.dart":   logic,
				"packages/p/test/a/b_test.dart": {file: &syntax.File{}, isTest: true},
			},
			changed: []string{"packages/p/lib/src/a/b.dart"},
		},
		{
			name: "mirrored directory of tests covers a split file",
			tree: map[string]fixture{
				"packages/p/lib/src/a/b.dart":            logic,
				"packages/p/test/a/b/part_one_test.dart": {file: &syntax.File{}, isTest: true},
			},
			changed: []string{"packages/p/lib/src/a/b.dart"},
		},
		{
			name: "a test of a sibling does not cover it",
			tree: map[string]fixture{
				"packages/p/lib/src/a/b.dart":   logic,
				"packages/p/test/a/c_test.dart": {file: &syntax.File{}, isTest: true},
			},
			changed: []string{"packages/p/lib/src/a/b.dart"},
			want: []string{
				"packages/p/lib/src/a/b.dart:1: no test at packages/p/test/a/b_test.dart",
			},
		},
		{
			name:    "contract only file is exempt",
			tree:    map[string]fixture{"lib/src/port.dart": contract},
			changed: []string{"lib/src/port.dart"},
		},
	})
}

func TestAnalyze_Exemptions(t *testing.T) {
	t.Parallel()

	logic := logicFixture()
	runCases(t, []analyzeCase{
		{
			name:    "param exempt glob",
			tree:    map[string]fixture{"lib/src/gen/x.dart": logic},
			changed: []string{"lib/src/gen/x.dart"},
			params:  pass.ParamSet{"exempt": []any{"lib/src/gen/**"}},
		},
		{
			name:    "generated file",
			tree:    map[string]fixture{"lib/src/x.dart": {file: &syntax.File{}, generated: true}},
			changed: []string{"lib/src/x.dart"},
		},
		{
			name: "test file itself",
			tree: map[string]fixture{
				"lib/src/x_test.dart": {file: &syntax.File{}, isTest: true},
			},
			changed: []string{"lib/src/x_test.dart"},
		},
		{
			name:    "public barrel outside src",
			tree:    map[string]fixture{"lib/p.dart": logic},
			changed: []string{"lib/p.dart"},
		},
		{
			name:    "unchanged files are not judged",
			tree:    map[string]fixture{"lib/src/a.dart": logic, "lib/src/b.dart": logic},
			changed: []string{"lib/src/b.dart"},
			want:    []string{"lib/src/b.dart:1: no test at test/b_test.dart"},
		},
		{
			name:    "invalid exempt pattern is reported",
			tree:    map[string]fixture{"lib/p.dart": logic},
			changed: []string{"lib/p.dart"},
			params:  pass.ParamSet{"exempt": []any{"a//b"}},
			want: []string{
				".pulsarules.yaml:0: invalid exempt pattern \"a//b\": compile glob \"a//b\": empty path segment",
			},
		},
	})
}
