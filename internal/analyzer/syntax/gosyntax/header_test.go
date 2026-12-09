package gosyntax

import (
	"context"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type headerKey struct {
	header        bool
	pkg, pkgPath  string
	ignored, fail bool
}

func TestSummarizeHeader(t *testing.T) {
	t.Parallel()

	const module = "example.com/mod"
	testCases := []struct {
		name        string
		body        string
		wantPackage string
		wantImports []string
		wantIgnored bool
		wantParse   bool
	}{
		{
			name: "clean file", body: "package pkg\nimport \"example.com/mod/x\"\n",
			wantPackage: "pkg", wantImports: []string{`"example.com/mod/x"`},
		},
		{
			name: "build ignored file", body: "//go:build ignore\n\npackage main\n",
			wantPackage: "main", wantIgnored: true,
		},
		{
			name:        "error after the import block keeps the imports",
			body:        "package pkg\nimport \"example.com/mod/x\"\nfunc broken( {\n",
			wantPackage: "pkg", wantImports: []string{`"example.com/mod/x"`}, wantParse: true,
		},
		{
			name:        "stray token after the import block keeps the imports",
			body:        "package pkg\nimport \"example.com/mod/x\"\n#\n",
			wantPackage: "pkg", wantImports: []string{`"example.com/mod/x"`}, wantParse: true,
		},
		{
			name:        "error inside the import block drops the imports",
			body:        "package pkg\n\nimport (\n\t\"example.com/mod/x\"\n\t!!!\n)\n",
			wantPackage: "pkg", wantParse: true,
		},
		{
			name:        "unterminated import block drops the imports",
			body:        "package pkg\nimport (\n\t\"example.com/mod/x\"\n",
			wantPackage: "pkg", wantParse: true,
		},
		{
			name:        "an import after a declaration is not an import",
			body:        "package pkg\nfunc f() {}\nimport \"example.com/mod/x\"\n",
			wantPackage: "pkg", wantParse: true,
		},
		{name: "not go source", body: "not go source", wantParse: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cache := astcache.New()
			_, _ = cache.Parse("pkg/a.go", []byte(testCase.body))
			got, err := New(cache).Summarize(context.Background(), syntax.Corpus{
				Sources: []syntax.Source{{Path: "pkg/a.go", Content: []byte(testCase.body)}},
				Module:  func() string { return module },
			})
			if err != nil {
				t.Fatalf("Summarize: %v", err)
			}
			file := got["pkg/a.go"]
			var literals []string
			for _, imported := range file.Imports {
				literals = append(literals, imported.Literal)
			}
			gotKey := headerKey{
				file.Caps.Has(syntax.CapHeader), file.Package, file.PackagePath,
				file.BuildIgnored, file.ParseError != "",
			}
			wantKey := headerKey{
				true,
				testCase.wantPackage,
				module + "/pkg",
				testCase.wantIgnored,
				testCase.wantParse,
			}
			if gotKey != wantKey || !slices.Equal(literals, testCase.wantImports) {
				t.Fatalf("header = %+v, imports %q", file, literals)
			}
		})
	}
}
