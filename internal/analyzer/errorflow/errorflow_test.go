package errorflow

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type fixture struct {
	text      string
	file      *syntax.File
	isTest    bool
	generated bool
}

type stubProvider map[string]*syntax.File

func (stub stubProvider) Languages() []language.ID {
	return []language.ID{
		language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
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

func contextOf(files map[string]fixture, params pass.ParamSet) *pass.Context {
	summaries := stubProvider{}
	contents := fstest.MapFS{}
	changed := make([]pass.FileChange, 0, len(files))
	sources := make([]syntax.Source, 0, len(files))
	for _, path := range slices.Sorted(maps.Keys(files)) {
		item := files[path]
		summaries[path] = item.file
		contents[path] = &fstest.MapFile{Data: []byte(item.text)}
		changed = append(changed, pass.FileChange{
			Path:      path,
			Extension: filepath.Ext(path),
			IsTest:    item.isTest,
			Generated: item.generated,
		})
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

func rendered(found []string) []string {
	slices.Sort(found)
	return found
}

func kernelFixture() fixture {
	return fixture{file: &syntax.File{Classes: []syntax.Class{
		{Name: "DomainError", Supers: []string{"Exception"}},
		{Name: "NotFoundError", Supers: []string{"DomainError"}},
		{Name: "GoneError", Supers: []string{"NotFoundError"}},
	}}}
}

func raise(line int, name string) *syntax.File {
	return &syntax.File{
		Throws: []syntax.Throw{{Line: line, Kind: syntax.ThrowRaise, Type: name}},
	}
}

func catching(line int, name string) *syntax.File {
	return &syntax.File{Catches: []syntax.Catch{{Line: line, Type: name}}}
}

type analyzeCase struct {
	name   string
	files  map[string]fixture
	params pass.ParamSet
	want   []string
}

func runCases(t *testing.T, testCases []analyzeCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			params := maps.Clone(testCase.params)
			if params == nil {
				params = pass.ParamSet{}
			}
			if _, configured := params["edges"]; !configured {
				params["edges"] = []any{}
			}
			found := NewAnalyzer().Analyze(contextOf(testCase.files, params))
			got := make([]string, 0, len(found))
			for _, item := range found {
				got = append(got, fmt.Sprintf("%s:%d: %s", item.File, item.Line, item.Message))
			}
			if !slices.Equal(rendered(got), rendered(slices.Clone(testCase.want))) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Throws(t *testing.T) {
	t.Parallel()

	kernel := kernelFixture()
	runCases(t, []analyzeCase{
		{name: "clean file", files: map[string]fixture{"lib/a.dart": {file: &syntax.File{}}}},
		{
			name: "untagged throw",
			files: map[string]fixture{"lib/a.dart": {
				text: "void f() {\n  throw StateError('x');\n}\n", file: raise(2, "StateError"),
			}},
			want: []string{"lib/a.dart:2: throw without a tag"},
		},
		{
			name: "panic tag on the line above",
			files: map[string]fixture{"lib/a.dart": {
				text: "void f() {\n  // panic: unreachable\n  throw StateError('x');\n}\n",
				file: raise(3, "StateError"),
			}},
		},
		{
			name: "framework tag on the same line",
			files: map[string]fixture{"lib/a.dart": {
				text: "Never f() => throw StateError('x'); // framework: host contract\n",
				file: raise(1, "StateError"),
			}},
		},
		{
			name: "tag two lines above does not count",
			files: map[string]fixture{"lib/a.dart": {
				text: "// panic: far\n\nthrow x;\n", file: raise(3, ""),
			}},
			want: []string{"lib/a.dart:3: throw without a tag"},
		},
		{
			name: "domain error fails even when tagged",
			files: map[string]fixture{
				"lib/kernel.dart": kernel,
				"lib/a.dart": {
					text: "// panic: no\nthrow const GoneError();\n",
					file: raise(2, "GoneError"),
				},
			},
			want: []string{"lib/a.dart:2: throws GoneError"},
		},
		{
			name: "never_throw type fails even when tagged",
			files: map[string]fixture{"lib/a.dart": {
				text: "// framework: no\nthrow Redirect('/x');\n", file: raise(2, "Redirect"),
			}},
			params: pass.ParamSet{paramNeverThrow: []any{"Redirect"}},
			want:   []string{"lib/a.dart:2: throws Redirect"},
		},
		{
			name: "rethrow and throwWithStackTrace",
			files: map[string]fixture{"lib/a.dart": {file: &syntax.File{Throws: []syntax.Throw{
				{Line: 4, Kind: syntax.ThrowRethrow, Type: "rethrow"},
				{Line: 6, Kind: syntax.ThrowRethrow, Type: "throwWithStackTrace"},
			}}}},
			want: []string{"lib/a.dart:4: rethrow", "lib/a.dart:6: throwWithStackTrace"},
		},
		{
			name: "framework throw untagged and tagged",
			files: map[string]fixture{"src/a.ts": {
				text: "error(404);\n// framework: kit\nredirect(303, '/x');\nredirect(303, '/y');\n",
				file: &syntax.File{Throws: []syntax.Throw{
					{Line: 1, Kind: syntax.ThrowFramework, Type: "error"},
					{Line: 3, Kind: syntax.ThrowFramework, Type: "redirect"},
					{Line: 4, Kind: syntax.ThrowFramework, Type: "redirect"},
				}},
			}},
			want: []string{
				"src/a.ts:1: framework throw without a tag",
				"src/a.ts:4: framework throw without a tag",
			},
		},
	})
}

func TestAnalyze_CatchesAndEdges(t *testing.T) {
	t.Parallel()

	kernel := kernelFixture()
	runCases(t, []analyzeCase{
		{
			name:  "catch outside the edges",
			files: map[string]fixture{"lib/a.dart": {file: catching(4, "")}},
			want:  []string{"lib/a.dart:4: catch outside the error edges"},
		},
		{
			name:  "promise catch in typescript",
			files: map[string]fixture{"src/a.ts": {file: catching(4, "")}},
			want:  []string{"src/a.ts:4: catch outside the error edges"},
		},
		{
			name:  "promise catch in javascript",
			files: map[string]fixture{"src/a.js": {file: catching(4, "")}},
			want:  []string{"src/a.js:4: catch outside the error edges"},
		},
		{
			name:   "third-party catch in an edge file",
			files:  map[string]fixture{"lib/a.dart": {file: catching(4, "")}},
			params: pass.ParamSet{paramEdges: []any{"lib/a.dart  # edge: fetch"}},
		},
		{
			name: "edge file still may not catch a domain error",
			files: map[string]fixture{
				"lib/kernel.dart": kernel,
				"lib/a.dart": {file: &syntax.File{Catches: []syntax.Catch{
					{Line: 4, Type: "GoneError"}, {Line: 9},
				}}},
			},
			params: pass.ParamSet{paramEdges: []any{"lib/a.dart  # edge: jsonDecode"}},
			want:   []string{"lib/a.dart:4: catches GoneError"},
		},
		{
			name: "domain root is configurable",
			files: map[string]fixture{
				"lib/kernel.dart": {file: &syntax.File{Classes: []syntax.Class{
					{Name: "Failure", Supers: []string{"Exception"}},
					{Name: "Gone", Supers: []string{"Failure"}},
				}}},
				"lib/a.dart": {file: catching(2, "Gone")},
			},
			params: pass.ParamSet{paramDomainRoot: "Failure"},
			want:   []string{"lib/a.dart:2: catches Gone"},
		},
	})
}

func TestAnalyze_StaleEdgesAndScope(t *testing.T) {
	t.Parallel()

	runCases(t, []analyzeCase{
		{
			name:  "edge without a third-party catch is stale",
			files: map[string]fixture{"lib/a.dart": {file: &syntax.File{}}},
			params: pass.ParamSet{
				paramEdges: []any{"lib/a.dart  # edge: fetch"},
			},
			want: []string{"lib/a.dart:1: listed as an error edge without a third-party catch"},
		},
		{
			name:   "edge naming a missing file is stale",
			files:  map[string]fixture{"lib/a.dart": {file: &syntax.File{}}},
			params: pass.ParamSet{paramEdges: []any{"lib/gone.dart  # edge: fetch"}},
			want:   []string{".pulsarules.yaml:0: error edge lib/gone.dart does not exist"},
		},
		{
			name: "edge outside the analyzed set but present is left alone",
			files: map[string]fixture{
				"lib/a.dart": {file: &syntax.File{}},
				"lib/b.go":   {file: &syntax.File{}},
			},
			params: pass.ParamSet{paramEdges: []any{"lib/b.go  # edge: fetch"}},
		},
		{
			name:   "edge entry without a reason",
			files:  map[string]fixture{"lib/a.dart": {file: &syntax.File{}}},
			params: pass.ParamSet{paramEdges: []any{"lib/a.dart"}},
			want: []string{
				`.pulsarules.yaml:0: edge entry "lib/a.dart" has no "# edge: <why>" reason`,
			},
		},
		{
			name: "matcher",
			files: map[string]fixture{"test/a_test.dart": {
				isTest: true,
				file:   &syntax.File{Matchers: []syntax.Matcher{{Line: 2, Name: "throwsA"}}},
			}},
			want: []string{"test/a_test.dart:2: throwsA matcher"},
		},
		{
			name: "both-null result in production code",
			files: map[string]fixture{
				"lib/a.dart": {file: &syntax.File{NullResults: []syntax.NullResult{{Line: 3}}}},
			},
			want: []string{"lib/a.dart:3: result with both value and error null"},
		},
		{
			name: "both-null fake in a test passes",
			files: map[string]fixture{"test/a_test.dart": {
				isTest: true, file: &syntax.File{NullResults: []syntax.NullResult{{Line: 3}}},
			}},
		},
		{
			name:  "file outside the extensions is ignored",
			files: map[string]fixture{"lib/a.go": {file: catching(1, "")}},
		},
		{
			name:   "extensions param narrows the scope",
			files:  map[string]fixture{"lib/a.dart": {file: catching(1, "")}},
			params: pass.ParamSet{pass.ParamExtensions: []any{".ts"}},
		},
		{
			name:  "generated file is ignored",
			files: map[string]fixture{"lib/a.dart": {file: catching(1, ""), generated: true}},
		},
	})
}

func TestAnalyze_WithoutSyntax(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %v, want none", got)
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	got := Describe()
	if got.ID != ID || got.Rule != "dart-errors" {
		t.Fatalf("descriptor = %+v", got)
	}
	if !slices.Contains(got.Languages, language.JavaScript) {
		t.Fatalf("Languages = %v, want JavaScript listed", got.Languages)
	}
}

func TestAnalyze_IdleWithoutEdges(t *testing.T) {
	t.Parallel()

	files := map[string]fixture{"lib/a.dart": {file: raise(2, "StateError")}}
	if got := NewAnalyzer().Analyze(contextOf(files, nil)); len(got) != 0 {
		t.Fatalf("findings = %v, want none until edges is set", got)
	}
}
