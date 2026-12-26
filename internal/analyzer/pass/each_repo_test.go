package pass

import (
	"context"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type repoProvider struct{}

func (repoProvider) Languages() []language.ID { return []language.ID{language.Go} }

func (repoProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		file := &syntax.File{Path: src.Path, Caps: syntax.CapFunctions | syntax.CapFingerprint}
		switch src.Path {
		case "bad.go":
			file.ParseError = "broken"
		case "lexed.go":
			file.Caps = syntax.CapComments
		}
		files[src.Path] = file
	}
	return files, nil
}

func repoCache(paths ...string) *syntax.Cache {
	sources := make([]syntax.Source, 0, len(paths))
	for _, path := range paths {
		sources = append(sources, syntax.Source{Path: path})
	}
	return syntax.NewCache([]syntax.Provider{repoProvider{}}, syntax.Corpus{
		Sources: sources,
		Read:    func(string) ([]byte, bool) { return []byte("package p"), true },
	})
}

func repoPaths(ctx *Context, needs syntax.Caps) []string {
	var got []string
	for file := range ctx.RepoUnits(needs) {
		got = append(got, file.Path)
	}
	return got
}

func unitsAtPaths(ctx *Context, needs syntax.Caps, paths ...string) []string {
	var got []string
	for file := range ctx.UnitsAt(paths, needs) {
		got = append(got, file.Path)
	}
	return got
}

func TestContext_RepoUnits(t *testing.T) {
	t.Parallel()

	const needs = syntax.CapFunctions | syntax.CapFingerprint
	testCases := []struct {
		name string
		ctx  *Context
		want []string
	}{
		{"neither cache nor repo", &Context{}, nil},
		{
			"repo cache beats the changed cache",
			&Context{
				Syntax:     repoCache("changed.go"),
				RepoSyntax: func() *syntax.Cache { return repoCache("b.go", "a.go") },
			},
			[]string{"a.go", "b.go"},
		},
		{
			"changed cache is the fallback",
			&Context{Syntax: repoCache("only.go")},
			[]string{"only.go"},
		},
		{
			"parse errors and missing caps are dropped",
			&Context{RepoSyntax: func() *syntax.Cache {
				return repoCache("ok.go", "bad.go", "lexed.go")
			}},
			[]string{"ok.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := repoPaths(testCase.ctx, needs); !slices.Equal(got, testCase.want) {
				t.Fatalf("RepoUnits() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestContext_RepoUnits_BuiltOnce(t *testing.T) {
	t.Parallel()

	builds := 0
	ctx := &Context{RepoSyntax: func() *syntax.Cache {
		builds++
		return repoCache("a.go")
	}}
	for range 3 {
		repoPaths(ctx, 0)
	}
	if builds != 1 {
		t.Fatalf("repo cache built %d times, want 1", builds)
	}
}

func TestUnitsAt_FindsATestFile(t *testing.T) {
	t.Parallel()

	const needs = syntax.CapFunctions | syntax.CapFingerprint
	testCases := []struct {
		name  string
		ctx   *Context
		paths []string
		want  []string
	}{
		{
			name: "path syntax finds a test file outside the changed cache",
			ctx: &Context{
				Syntax: repoCache("changed.go"),
				PathSyntax: func(paths []string) *syntax.Cache {
					return repoCache(paths...)
				},
			},
			paths: []string{"web/test/harness/wait_test.go"},
			want:  []string{"web/test/harness/wait_test.go"},
		},
		{
			name:  "changed cache is the fallback",
			ctx:   &Context{Syntax: repoCache("a.go", "b.go")},
			paths: []string{"b.go", "a.go"},
			want:  []string{"b.go", "a.go"},
		},
		{
			name: "parse errors and missing caps are dropped",
			ctx: &Context{PathSyntax: func(paths []string) *syntax.Cache {
				return repoCache(paths...)
			}},
			paths: []string{"ok.go", "bad.go", "lexed.go"},
			want:  []string{"ok.go"},
		},
		{
			name:  "missing path is skipped",
			ctx:   &Context{Syntax: repoCache("ok.go")},
			paths: []string{"ok.go", "gone.go"},
			want:  []string{"ok.go"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := unitsAtPaths(testCase.ctx, needs, testCase.paths...)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("UnitsAt() = %v, want %v", got, testCase.want)
			}
		})
	}
}
