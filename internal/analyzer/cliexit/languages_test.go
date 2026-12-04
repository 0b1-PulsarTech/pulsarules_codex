package cliexit

import (
	"context"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type factsProvider struct {
	langs []language.ID
	calls []syntax.Call
}

func (provider factsProvider) Languages() []language.ID { return provider.langs }

func (provider factsProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, source := range corpus.Sources {
		files[source.Path] = &syntax.File{
			Path: source.Path, Caps: syntax.CapCalls, Calls: provider.calls,
		}
	}
	return files, nil
}

func exitCallOf(pkg, receiver, name string, code int) []syntax.Call {
	return []syntax.Call{{
		Line: 2, EndLine: 2, Package: pkg, Receiver: receiver, Name: name,
		Args: []syntax.Arg{{Int: code, HasInt: true}},
	}}
}

type languageCase struct {
	name  string
	path  string
	lang  language.ID
	calls []syntax.Call
	want  int
}

func languageCases() []languageCase {
	python := func(name, pkg, recv, fn string, code, want int) languageCase {
		return languageCase{
			name,
			"cmd/acme/cli.py",
			language.Python,
			exitCallOf(pkg, recv, fn, code),
			want,
		}
	}
	typescript := func(name, recv string, code, want int) languageCase {
		return languageCase{
			name, "cmd/acme/cli.ts", language.TypeScript, exitCallOf("", recv, "exit", code), want,
		}
	}
	dart := func(name, pkg string, want int) languageCase {
		return languageCase{
			name,
			"cmd/acme/cli.dart",
			language.Dart,
			exitCallOf(pkg, "", "exit", 3),
			want,
		}
	}
	return []languageCase{
		python("python sys.exit 3", "sys", "sys", "exit", 3, 1),
		python("python os._exit 7", "os", "os", "_exit", 7, 1),
		python("python allowed code", "sys", "sys", "exit", 2, 0),
		python("python local exit", "", "", "exit", 3, 0),
		typescript("typescript process.exit 3", "process", 3, 1),
		typescript("typescript allowed code", "process", 1, 0),
		typescript("typescript other receiver", "ctx", 3, 0),
		dart("dart io exit 3", "dart:io", 1),
		dart("dart unprefixed exit", "", 0),
	}
}

func TestAnalyzeOtherLanguages(t *testing.T) {
	t.Parallel()

	for _, testCase := range languageCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			provider := factsProvider{langs: []language.ID{testCase.lang}, calls: testCase.calls}
			cache := syntax.NewCache(
				[]syntax.Provider{provider},
				syntax.Corpus{
					Sources: []syntax.Source{{Path: testCase.path}},
					Read:    func(string) ([]byte, bool) { return []byte("x\n"), true },
					Module:  func() string { return "" },
				},
			)
			ctx := &pass.Context{
				Syntax:       cache,
				ChangedFiles: []pass.FileChange{{Path: testCase.path}},
			}
			if got := len(NewAnalyzer().Analyze(ctx)); got != testCase.want {
				t.Fatalf("findings = %d, want %d", got, testCase.want)
			}
		})
	}
}
