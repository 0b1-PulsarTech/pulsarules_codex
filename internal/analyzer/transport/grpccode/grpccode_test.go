package grpccode

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		ctx  *pass.Context
	}{
		{name: "no cache and no files", ctx: &pass.Context{}},
		{name: "test file skipped", ctx: testFileContext()},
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
			if got := NewAnalyzer().Analyze(testCase.ctx); len(got) != 0 {
				t.Fatalf("got %d findings, want 0", len(got))
			}
		})
	}
}

type checkCase struct {
	name   string
	source string
	expect int
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(importCases(), usageCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeSource(t, "package p\n"+testCase.source)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
			if testCase.expect > 0 && !strings.Contains(got[0].Message, "codes.Unknown") {
				t.Fatalf("message = %q", got[0].Message)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	if got := Describe(); got.ID != ID || got.Rule != "grpc" {
		t.Fatalf("descriptor = %+v", got)
	}
}

func analyzeSource(t *testing.T, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse("foo.go", []byte(source)); err != nil {
		t.Fatal(err)
	}
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:       summaries(cache, "foo.go"),
		ChangedFiles: []pass.FileChange{{Path: "foo.go", Extension: ".go"}},
	})
}

func summaries(cache *astcache.Cache, path string) *syntax.Cache {
	read := func(string) ([]byte, bool) { return nil, true }
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
}

func testFileContext() *pass.Context {
	cache := astcache.New()
	if _, err := cache.Parse("x_test.go", []byte(
		"package p\nimport \"google.golang.org/grpc/codes\"\nvar c = codes.Unknown\n",
	)); err != nil {
		return &pass.Context{}
	}
	return &pass.Context{
		Syntax:       summaries(cache, "x_test.go"),
		ChangedFiles: []pass.FileChange{{Path: "x_test.go", Extension: ".go", IsTest: true}},
	}
}

func importCases() []checkCase {
	return []checkCase{
		{
			name:   "plain import is flagged",
			source: "import \"google.golang.org/grpc/codes\"\nvar c = codes.Unknown\n",
			expect: 1,
		},
		{
			name:   "aliased import is flagged",
			source: "import rpccodes \"google.golang.org/grpc/codes\"\nvar c = rpccodes.Unknown\n",
			expect: 1,
		},
		{
			name: "status error argument is flagged",
			source: "import (\n\tc \"google.golang.org/grpc/codes\"\n\t\"google.golang.org/grpc/status\"\n)\n" +
				"func f() error { return status.Error(c.Unknown, \"x\") }\n",
			expect: 1,
		},
		{
			name:   "dot import is flagged",
			source: "import . \"google.golang.org/grpc/codes\"\nvar c = Unknown\n",
			expect: 1,
		},
		{
			name:   "other code is clean",
			source: "import \"google.golang.org/grpc/codes\"\nvar c = codes.Internal\n",
		},
		{
			name:   "same name from another package is clean",
			source: "import codes \"example.test/codes\"\nvar c = codes.Unknown\n",
		},
		{
			name:   "alias shadowing the real package name is clean",
			source: "import codes \"example.test/other\"\nimport g \"google.golang.org/grpc/codes\"\nvar c = codes.Unknown\nvar d = g.OK\n",
		},
		{
			name:   "local variable named like the package is clean",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f() { codes := struct{ Unknown int }{}; _ = codes.Unknown }\n",
		},
		{
			name:   "no grpc import is clean",
			source: "var c = codes.Unknown\n",
		},
	}
}

func usageCases() []checkCase {
	return []checkCase{
		{
			name:   "comparison is clean",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f(c codes.Code) bool { return c == codes.Unknown }\n",
		},
		{
			name:   "inequality in a condition is clean",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f(c codes.Code) { if c != codes.Unknown { return } }\n",
		},
		{
			name:   "case clause is clean",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f(c codes.Code) { switch c { case codes.Unknown: } }\n",
		},
		{
			name:   "return operand is flagged",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f() codes.Code { return codes.Unknown }\n",
			expect: 1,
		},
		{
			name:   "assignment is flagged",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f() { var c codes.Code; c = codes.Unknown; _ = c }\n",
			expect: 1,
		},
		{
			name:   "parenthesized value is flagged",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f() codes.Code { return (codes.Unknown) }\n",
			expect: 1,
		},
		{
			name:   "channel send is flagged",
			source: "import \"google.golang.org/grpc/codes\"\nfunc f(ch chan codes.Code) { ch <- codes.Unknown }\n",
			expect: 1,
		},
		{
			name:   "composite literal value is flagged",
			source: "import \"google.golang.org/grpc/codes\"\nvar m = map[string]codes.Code{\"a\": codes.Unknown}\nvar s = []codes.Code{codes.Unknown}\n",
			expect: 2,
		},
		{
			name:   "composite literal key is clean",
			source: "import \"google.golang.org/grpc/codes\"\nvar m = map[codes.Code]int{codes.Unknown: 1}\n",
		},
		{
			name:   "dot import selector is clean",
			source: "import . \"google.golang.org/grpc/codes\"\nvar x struct{ Unknown int }\nvar y = x.Unknown\n",
		},
		{
			name:   "dot import struct key is clean",
			source: "import . \"google.golang.org/grpc/codes\"\ntype T struct{ Unknown int }\nvar y = T{Unknown: 1}\n",
		},
	}
}
