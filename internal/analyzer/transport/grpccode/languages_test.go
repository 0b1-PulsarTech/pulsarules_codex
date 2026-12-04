package grpccode

import (
	"context"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type refsProvider struct {
	langs []language.ID
	refs  []syntax.Ref
}

func (provider refsProvider) Languages() []language.ID { return provider.langs }

func (provider refsProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, source := range corpus.Sources {
		files[source.Path] = &syntax.File{
			Path: source.Path, Caps: syntax.CapRefs, Refs: provider.refs,
		}
	}
	return files, nil
}

func TestAnalyzeOtherLanguages(t *testing.T) {
	t.Parallel()

	produced := func(pkg, name string) []syntax.Ref {
		return []syntax.Ref{{Line: 3, Package: pkg, Name: name, Produced: true}}
	}
	testCases := []struct {
		name string
		path string
		lang language.ID
		refs []syntax.Ref
		want int
	}{
		{
			"python unknown",
			"svc/acme.py",
			language.Python,
			produced("grpc", "StatusCode.UNKNOWN"),
			1,
		},
		{
			"python other code",
			"svc/acme.py",
			language.Python,
			produced("grpc", "StatusCode.INTERNAL"),
			0,
		},
		{
			"typescript unknown",
			"svc/acme.ts",
			language.TypeScript,
			produced("@grpc/grpc-js", "status.UNKNOWN"),
			1,
		},
		{
			"typescript other module",
			"svc/acme.ts",
			language.TypeScript,
			produced("acme", "status.UNKNOWN"),
			0,
		},
		{
			"dart unknown",
			"svc/acme.dart",
			language.Dart,
			produced("package:grpc/grpc.dart", "StatusCode.unknown"),
			1,
		},
		{
			"not produced",
			"svc/acme.py", language.Python,
			[]syntax.Ref{{Line: 3, Package: "grpc", Name: "StatusCode.UNKNOWN"}},
			0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cache := syntax.NewCache(
				[]syntax.Provider{
					refsProvider{langs: []language.ID{testCase.lang}, refs: testCase.refs},
				},
				syntax.Corpus{
					Sources: []syntax.Source{{Path: testCase.path}},
					Read:    func(string) ([]byte, bool) { return []byte("x\n"), true },
					Module:  func() string { return "" },
				},
			)
			ctx := &pass.Context{
				Syntax: cache, ChangedFiles: []pass.FileChange{{Path: testCase.path}},
			}
			if got := len(NewAnalyzer().Analyze(ctx)); got != testCase.want {
				t.Fatalf("findings = %d, want %d", got, testCase.want)
			}
		})
	}
}
