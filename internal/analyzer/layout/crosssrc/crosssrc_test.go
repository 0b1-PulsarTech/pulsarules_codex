package crosssrc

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

func (stub stubProvider) Languages() []language.ID { return []language.ID{language.Dart} }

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

func contextOf(
	files map[string]*syntax.File,
	pubspecs map[string]string,
	params pass.ParamSet,
) *pass.Context {
	summaries := stubProvider{}
	contents := fstest.MapFS{}
	for path, text := range pubspecs {
		contents[path] = &fstest.MapFile{Data: []byte(text)}
	}
	changed := make([]pass.FileChange, 0, len(files))
	sources := make([]syntax.Source, 0, len(files))
	for path, file := range files {
		contents[path] = &fstest.MapFile{Data: []byte("x")}
		summaries[path] = file
		changed = append(changed, pass.FileChange{Path: path, Extension: filepath.Ext(path)})
		sources = append(sources, syntax.Source{Path: path})
	}
	provider := source.NewFSProvider(contents, "", source.SkipSet{})
	return &pass.Context{
		ChangedFiles: changed,
		Sources:      provider,
		Syntax: syntax.NewCache([]syntax.Provider{summaries}, syntax.Corpus{
			Sources: sources, Read: provider.Read,
		}),
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}
}

func workspaceTree() map[string]string {
	return map[string]string{
		"pubspec.yaml":                "name: root\n",
		"packages/core/pubspec.yaml":  "name: core\n",
		"packages/wire/pubspec.yaml":  "name: wire # the transport\n",
		"app/pubspec.yaml":            "name: \"app_host\"\n",
		"packages/dup_a/pubspec.yaml": "name: dup\n",
		"packages/dup_b/pubspec.yaml": "name: dup\n",
	}
}

func importing(literals ...string) *syntax.File {
	file := &syntax.File{}
	for index, literal := range literals {
		file.Imports = append(file.Imports, syntax.Import{Literal: literal, Line: index + 1})
	}
	return file
}

type analyzeCase struct {
	name     string
	files    map[string]*syntax.File
	pubspecs map[string]string
	params   pass.ParamSet
	want     []string
}

func runCases(t *testing.T, testCases []analyzeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextOf(testCase.files, testCase.pubspecs, testCase.params)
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

func TestAnalyze_Imports(t *testing.T) {
	t.Parallel()

	workspace := workspaceTree()
	runCases(t, []analyzeCase{
		{
			name: "another workspace package's internals",
			files: map[string]*syntax.File{
				"packages/wire/lib/a.dart": importing("'package:core/src/x.dart'"),
			},
			pubspecs: workspace,
			want: []string{
				"packages/wire/lib/a.dart:1: imports package:core/src/x.dart, an internal of workspace package core",
			},
		},
		{
			name: "own internals through the package uri",
			files: map[string]*syntax.File{
				"packages/core/test/a_test.dart": importing("'package:core/src/x.dart'"),
			},
			pubspecs: workspace,
		},
		{
			name: "public barrel of another package",
			files: map[string]*syntax.File{
				"packages/wire/lib/a.dart": importing("'package:core/core.dart'"),
			},
			pubspecs: workspace,
		},
		{
			name: "third party internals are not judged",
			files: map[string]*syntax.File{
				"packages/wire/lib/a.dart": importing("'package:grpc/src/x.dart'"),
			},
			pubspecs: workspace,
		},
		{
			name: "relative and dart imports",
			files: map[string]*syntax.File{
				"packages/wire/lib/a.dart": importing("'src/x.dart'", "\"dart:io\""),
			},
			pubspecs: workspace,
		},
	})
}

func TestAnalyze_Ownership(t *testing.T) {
	t.Parallel()

	workspace := workspaceTree()
	runCases(t, []analyzeCase{
		{
			name: "an export is an import too",
			files: map[string]*syntax.File{"packages/wire/lib/a.dart": {
				Exports: []syntax.Import{{Literal: "\"package:core/src/y.dart\"", Line: 4}},
			}},
			pubspecs: workspace,
			want: []string{
				"packages/wire/lib/a.dart:4: imports package:core/src/y.dart, an internal of workspace package core",
			},
		},
		{
			name: "a file under no package is owned by the root",
			files: map[string]*syntax.File{
				"tool/a.dart": importing("'package:core/src/x.dart'"),
			},
			pubspecs: workspace,
			want: []string{
				"tool/a.dart:1: imports package:core/src/x.dart, an internal of workspace package core",
			},
		},
		{
			name: "nearest pubspec owns the file",
			files: map[string]*syntax.File{
				"app/lib/a.dart": importing(
					"'package:app_host/src/x.dart'",
					"'package:wire/src/y.dart'",
				),
			},
			pubspecs: workspace,
			want: []string{
				"app/lib/a.dart:2: imports package:wire/src/y.dart, an internal of workspace package wire",
			},
		},
		{
			name: "duplicate package names are still workspace packages",
			files: map[string]*syntax.File{
				"packages/wire/lib/a.dart": importing("'package:dup/src/x.dart'"),
			},
			pubspecs: workspace,
			want: []string{
				"packages/wire/lib/a.dart:1: imports package:dup/src/x.dart, an internal of workspace package dup",
			},
		},
		{
			name: "packages param replaces discovery",
			files: map[string]*syntax.File{
				"packages/wire/lib/a.dart": importing(
					"'package:grpc/src/x.dart'",
					"'package:core/src/y.dart'",
				),
			},
			pubspecs: workspace,
			params:   pass.ParamSet{"packages": []any{"grpc"}},
			want: []string{
				"packages/wire/lib/a.dart:1: imports package:grpc/src/x.dart, an internal of workspace package grpc",
			},
		},
		{
			name:     "no pubspec in the tree",
			files:    map[string]*syntax.File{"lib/a.dart": importing("'package:core/src/x.dart'")},
			pubspecs: nil,
		},
	})
}
