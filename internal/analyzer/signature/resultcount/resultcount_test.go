package resultcount

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()
	testCases := []struct {
		name string
		ctx  *pass.Context
	}{
		{name: "no cache and no files", ctx: &pass.Context{}},
		{
			name: "non-go file skipped",
			ctx: &pass.Context{
				ASTCache:     astcache.New(),
				ChangedFiles: []pass.FileChange{{Path: "foo.md", Extension: ".md"}},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := analyzer.Analyze(testCase.ctx); len(got) != 0 {
				t.Fatalf("got %d findings, want 0", len(got))
			}
		})
	}
}

type checkCase struct {
	name   string
	src    string
	limit  int
	expect int
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	testCases := append(firstCases(), secondCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeSource(t, testCase.src, testCase.limit)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
		})
	}
}

func firstCases() []checkCase {
	return []checkCase{
		{
			name:  "three results ok",
			src:   "package foo\nfunc f() (int, string, error) { return 0, \"\", nil }\n",
			limit: 3,
		},
		{
			name: "four results flagged",
			src: "package foo\nfunc f() (int, string, bool, error) " +
				"{ return 0, \"\", false, nil }\n",
			limit:  3,
			expect: 1,
		},
		{
			name:   "one field with four names flagged",
			src:    "package foo\nfunc f() (a, b, c, d int) { return }\n",
			limit:  3,
			expect: 1,
		},
		{
			name:  "grouped names count individually",
			src:   "package foo\nfunc f() (a, b int, c string) { return }\n",
			limit: 3,
		},
		{
			name: "method flagged",
			src: "package foo\ntype T struct{}\nfunc (T) f() (int, int, int, int) " +
				"{ return 0, 0, 0, 0 }\n",
			limit:  3,
			expect: 1,
		},
		{
			name:   "interface method flagged",
			src:    "package foo\ntype T interface {\n\tF() (int, int, int, int)\n}\n",
			limit:  3,
			expect: 1,
		},
	}
}

func secondCases() []checkCase {
	return []checkCase{
		{
			name:  "interface method within the limit",
			src:   "package foo\ntype T interface {\n\tF() (int, error)\n}\n",
			limit: 3,
		},
		{
			name:  "embedded interface ignored",
			src:   "package foo\ntype R interface{ Read() int }\ntype T interface {\n\tR\n}\n",
			limit: 3,
		},
		{
			name:   "func literal flagged",
			src:    "package foo\nvar f = func() (int, int, int, int) { return 0, 0, 0, 0 }\n",
			limit:  3,
			expect: 1,
		},
		{
			name:  "no results",
			src:   "package foo\nfunc f() {}\n",
			limit: 3,
		},
		{
			name:   "func type declaration flagged",
			src:    "package foo\ntype H func() (int, int, int, int)\n",
			limit:  3,
			expect: 1,
		},
		{
			name:  "func type declaration within the limit",
			src:   "package foo\ntype H func() (int, int)\n",
			limit: 3,
		},
		{
			name:  "struct field func type out of scope",
			src:   "package foo\ntype S struct{ F func() (int, int, int, int) }\n",
			limit: 3,
		},
		{
			name:  "func typed parameter out of scope",
			src:   "package foo\nfunc f(g func() (int, int, int, int)) {}\n",
			limit: 3,
		},
		{
			name:  "non func type declaration",
			src:   "package foo\ntype H int\n",
			limit: 3,
		},
	}
}

func analyzeSource(t *testing.T, src string, limit int) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	file, err := cache.Parse("foo.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	typeCheck(t, cache.FileSet(), file)
	reporter := finding.NewReporter("too-many-results", finding.SeverityWarning, finding.CatAST)
	summary, ok := summaries(cache, "foo.go", []byte(src)).Get("foo.go")
	if !ok {
		t.Fatal("no summary")
	}
	return checkFile(pass.FileChange{Path: "foo.go", Extension: ".go"}, summary, reporter, limit)
}

func summaries(cache *astcache.Cache, path string, content []byte) *syntax.Cache {
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}},
			Read:    func(string) ([]byte, bool) { return content, true },
			Module:  func() string { return "" },
		},
	)
}

func buildCtx(t *testing.T, src string, params pass.ParamSet) *pass.Context {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse("foo.go", []byte(src)); err != nil {
		t.Fatal(err)
	}
	ctx := &pass.Context{
		ASTCache: cache,
		Syntax:   summaries(cache, "foo.go", []byte(src)),
		Sources: source.NewFSProvider(fstest.MapFS{
			"foo.go": &fstest.MapFile{Data: []byte(src)},
		}, "", source.SkipSet{}),
		ChangedFiles: []pass.FileChange{{Path: "foo.go", Extension: ".go"}},
	}
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			"too-many-results": {Params: params},
		}}
	}
	return ctx
}

func typeCheck(t *testing.T, fset *token.FileSet, file *ast.File) {
	t.Helper()

	config := types.Config{}
	if _, err := config.Check("foo", fset, []*ast.File{file}, nil); err != nil {
		t.Fatalf("test input does not compile: %v", err)
	}
}

func TestAnalyze_EndToEnd(t *testing.T) {
	t.Parallel()

	two := "package foo\nfunc f() (int, error) { return 0, nil }\n"
	four := "package foo\nfunc f() (int, int, int, int) { return 0, 0, 0, 0 }\n"
	testCases := []struct {
		name      string
		src       string
		generated bool
		params    pass.ParamSet
		expect    int
	}{
		{name: "default limit flags four", src: four, expect: 1},
		{name: "default limit passes two", src: two},
		{name: "generated file skipped", src: four, generated: true},
		{
			name: "max_results lowers the limit",
			src:  two, params: pass.ParamSet{"max_results": 1}, expect: 1,
		},
		{
			name: "max_results raises the limit",
			src:  four, params: pass.ParamSet{"max_results": 4},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := buildCtx(t, testCase.src, testCase.params)
			ctx.ChangedFiles[0].Generated = testCase.generated
			got := NewAnalyzer().Analyze(ctx)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
		})
	}
}
