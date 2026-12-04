package pass

import (
	"context"
	"go/ast"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type fakeProvider struct {
	contents map[string][]byte
}

func (provider fakeProvider) Read(path string) ([]byte, bool) {
	src, ok := provider.contents[path]
	return src, ok
}

func (provider fakeProvider) Walk(func(path string, ext string) bool) {}

var _ source.Provider = fakeProvider{}

type brokenParseProvider struct{}

func (brokenParseProvider) Languages() []language.ID { return []language.ID{language.Go} }

func (brokenParseProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		file := &syntax.File{Path: src.Path}
		if src.Path == "bad.go" {
			file.ParseError = "broken"
		}
		files[src.Path] = file
	}
	return files, nil
}

func isGoFile(fc FileChange) bool { return fc.Extension == ".go" }

func changedGo(paths ...string) []FileChange {
	changed := make([]FileChange, 0, len(paths))
	for _, path := range paths {
		changed = append(changed, FileChange{Path: path, Extension: ".go"})
	}
	return changed
}

func findingFiles(findings []finding.Finding) []string {
	files := make([]string, 0, len(findings))
	for _, hit := range findings {
		files = append(files, hit.File)
	}
	return files
}

func echoSource(fc FileChange, _ []byte) []finding.Finding {
	return []finding.Finding{{File: fc.Path}}
}

func TestContext_EachSource(t *testing.T) {
	t.Parallel()

	skips := source.NewSkipSet([]string{"testdata"})
	readable := fakeProvider{contents: map[string][]byte{
		"a.go":                 []byte("package a"),
		"b.go":                 []byte("package b"),
		"c.md":                 []byte("# c"),
		"pkg/testdata/skip.go": []byte("package skip"),
	}}
	testCases := []struct {
		name string
		ctx  *Context
		want []string
	}{
		{
			name: "nil Sources yields nothing",
			ctx:  &Context{ChangedFiles: changedGo("a.go")},
		},
		{
			name: "skipped path is not read even when eligible",
			ctx: &Context{
				Sources: readable, Skips: skips,
				ChangedFiles: changedGo("pkg/testdata/skip.go", "a.go"),
			},
			want: []string{"a.go"},
		},
		{
			name: "ineligible extension is skipped",
			ctx: &Context{
				Sources:      readable,
				ChangedFiles: append(changedGo("a.go"), FileChange{Path: "c.md", Extension: ".md"}),
			},
			want: []string{"a.go"},
		},
		{
			name: "unreadable source is skipped",
			ctx: &Context{
				Sources: readable, ChangedFiles: changedGo("missing.go", "a.go"),
			},
			want: []string{"a.go"},
		},
		{
			name: "order of ChangedFiles is preserved",
			ctx: &Context{
				Sources: readable, ChangedFiles: changedGo("b.go", "a.go"),
			},
			want: []string{"b.go", "a.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := findingFiles(testCase.ctx.EachSource(isGoFile, echoSource))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("EachSource() files = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestContext_EachGoFile(t *testing.T) {
	t.Parallel()

	newCache := func() *astcache.Cache {
		cache := astcache.New()
		for _, path := range []string{"a.go", "b.go", "testdata/x.go"} {
			if _, err := cache.Parse(path, []byte("package p\n")); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
		}
		return cache
	}
	skips := source.NewSkipSet([]string{"testdata"})
	testCases := []struct {
		name string
		ctx  *Context
		want []string
	}{
		{
			name: "nil ASTCache yields nothing",
			ctx:  &Context{ChangedFiles: changedGo("a.go")},
		},
		{
			name: "skipped and unparsed paths are not visited",
			ctx: &Context{
				ASTCache: newCache(), Skips: skips,
				ChangedFiles: changedGo("testdata/x.go", "missing.go", "a.go"),
			},
			want: []string{"a.go"},
		},
		{
			name: "non-Go extension is ineligible",
			ctx: &Context{
				ASTCache:     newCache(),
				ChangedFiles: []FileChange{{Path: "a.go", Extension: ".txt"}},
			},
		},
		{
			name: "order of ChangedFiles is preserved",
			ctx: &Context{
				ASTCache: newCache(), ChangedFiles: changedGo("b.go", "a.go"),
			},
			want: []string{"b.go", "a.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := testCase.ctx.EachGoFile(func(fc FileChange, file *ast.File) []finding.Finding {
				if file == nil {
					t.Fatalf("nil *ast.File for %s", fc.Path)
				}
				return echoSource(fc, nil)
			})
			if !slices.Equal(findingFiles(got), testCase.want) {
				t.Fatalf("EachGoFile() files = %v, want %v", findingFiles(got), testCase.want)
			}
		})
	}
}

func TestContext_EachSyntaxFile(t *testing.T) {
	t.Parallel()

	skips := source.NewSkipSet([]string{"testdata", "vendor"})
	testCases := []struct {
		name     string
		changed  []string
		withTree bool
		want     []string
	}{
		{"visits every file in order", []string{"b.go", "a.go"}, true, []string{"b.go", "a.go"}},
		{"parse error is skipped", []string{"a.go", "bad.go"}, true, []string{"a.go"}},
		{"file no provider handles is skipped", []string{"a.txt"}, true, nil},
		{
			"skipped dirs are not visited",
			[]string{"a.go", "testdata/x.go", "vendor/m/y.go"},
			true,
			[]string{"a.go"},
		},
		{"nil cache visits nothing", []string{"a.go"}, false, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &Context{Skips: skips}
			var corpus []syntax.Source
			for _, path := range testCase.changed {
				ctx.ChangedFiles = append(ctx.ChangedFiles, FileChange{Path: path})
				corpus = append(corpus, syntax.Source{Path: path})
			}
			if testCase.withTree {
				read := func(string) ([]byte, bool) { return nil, true }
				ctx.Syntax = syntax.NewCache(
					[]syntax.Provider{brokenParseProvider{}},
					syntax.Corpus{Sources: corpus, Read: read},
				)
			}
			got := ctx.EachSyntaxFile(func(fc FileChange, _ *syntax.File) []finding.Finding {
				return echoSource(fc, nil)
			})
			if !slices.Equal(findingFiles(got), testCase.want) {
				t.Fatalf("EachSyntaxFile() files = %v, want %v", findingFiles(got), testCase.want)
			}
		})
	}
}

type unitProvider struct {
	caps    map[string]syntax.Caps
	partial map[string][]syntax.Span
	broken  map[string]string
}

func (unitProvider) Languages() []language.ID { return []language.ID{language.Go} }

func (provider unitProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		files[src.Path] = &syntax.File{
			Path:       src.Path,
			Caps:       provider.caps[src.Path],
			Partial:    provider.partial[src.Path],
			ParseError: provider.broken[src.Path],
			Functions: []syntax.Function{
				{Name: "ok", Line: 1, BodyEnd: 4},
				{Name: "hit", Line: 10, BodyEnd: 14},
			},
		}
	}
	return files, nil
}

func TestContext_EachUnit(t *testing.T) {
	t.Parallel()

	const needs = syntax.CapFunctions | syntax.CapNames
	testCases := []struct {
		name      string
		needs     syntax.Caps
		caps      map[string]syntax.Caps
		partial   map[string][]syntax.Span
		wantFiles []string
		wantFuncs map[string]int
	}{
		{
			name: "covered file is visited", needs: needs,
			caps:      map[string]syntax.Caps{"a.go": needs, "b.go": needs},
			wantFiles: []string{"a.go", "b.go"},
			wantFuncs: map[string]int{"a.go": 2, "b.go": 2},
		},
		{
			name: "file lacking a needed cap is skipped", needs: needs,
			caps:      map[string]syntax.Caps{"a.go": syntax.CapFunctions, "b.go": needs},
			wantFiles: []string{"b.go"},
			wantFuncs: map[string]int{"b.go": 2},
		},
		{
			name: "no needs visits an unstamped file", needs: 0,
			caps:      map[string]syntax.Caps{},
			wantFiles: []string{"a.go", "b.go"},
			wantFuncs: map[string]int{"a.go": 2, "b.go": 2},
		},
		{
			name: "function overlapping a partial span is withheld", needs: needs,
			caps:      map[string]syntax.Caps{"a.go": needs, "b.go": needs},
			partial:   map[string][]syntax.Span{"a.go": {{Line: 11, EndLine: 12}}},
			wantFiles: []string{"a.go", "b.go"},
			wantFuncs: map[string]int{"a.go": 1, "b.go": 2},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &Context{ChangedFiles: changedGo("a.go", "b.go")}
			read := func(string) ([]byte, bool) { return nil, true }
			ctx.Syntax = syntax.NewCache(
				[]syntax.Provider{unitProvider{
					caps: testCase.caps, partial: testCase.partial,
				}},
				syntax.Corpus{
					Sources: []syntax.Source{{Path: "a.go"}, {Path: "b.go"}}, Read: read,
				},
			)
			funcs := map[string]int{}
			got := ctx.EachUnit(
				testCase.needs,
				func(fc FileChange, file *syntax.File) []finding.Finding {
					funcs[fc.Path] = len(file.Functions)
					return echoSource(fc, nil)
				},
			)
			if !slices.Equal(findingFiles(got), testCase.wantFiles) {
				t.Fatalf("EachUnit() files = %v, want %v", findingFiles(got), testCase.wantFiles)
			}
			for path, want := range testCase.wantFuncs {
				if funcs[path] != want {
					t.Fatalf("EachUnit() %s functions = %d, want %d", path, funcs[path], want)
				}
			}
		})
	}
}
