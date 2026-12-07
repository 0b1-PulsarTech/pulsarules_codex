package strayoutput

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func goContext(t *testing.T, files map[string]string) *pass.Context {
	t.Helper()

	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(files))
	changed := make([]pass.FileChange, 0, len(files))
	for path, content := range files {
		if _, err := cache.Parse(path, []byte(content)); err != nil {
			t.Fatal(err)
		}
		sources = append(sources, syntax.Source{Path: path})
		changed = append(changed, pass.FileChange{
			Path: path, Extension: ".go", IsTest: strings.HasSuffix(path, "_test.go"),
		})
	}
	slices.SortFunc(changed, func(left, right pass.FileChange) int {
		return strings.Compare(left.Path, right.Path)
	})
	return &pass.Context{
		ASTCache: cache,
		Syntax: syntax.NewCache(
			[]syntax.Provider{gosyntax.New(cache)},
			syntax.Corpus{
				Sources: sources,
				Read:    func(path string) ([]byte, bool) { return []byte(files[path]), true },
				Module:  func() string { return "" },
			},
		),
		ChangedFiles: changed,
	}
}

func spotsOf(t *testing.T, ctx *pass.Context) []string {
	t.Helper()

	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true},
	}}
	return langfixture.Spots(NewAnalyzer().Analyze(ctx))
}

func TestAnalyze_Go(t *testing.T) {
	t.Parallel()

	const body = "\nimport \"fmt\"\n\nfunc run(w io.Writer) {\n\tfmt.Println(1)\n" +
		"\tfmt.Fprintln(w, 2)\n\tprintln(3)\n\tfmt.Sprintf(\"x\")\n\tlog.Println(4)\n}\n"
	ctx := goContext(t, map[string]string{
		"lib/a.go":          "package lib\n" + body,
		"cmd/tool/m.go":     "package main\n" + body,
		"lib/a_test.go":     "package lib\n" + body,
		"lib/testutil/h.go": "package testutil\n" + body,
	})
	want := []string{"lib/a.go:6", "lib/a.go:8"}
	if got := spotsOf(t, ctx); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Scripts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript console and library",
			files: map[string]string{
				"src/a.ts":      "console.log(1);\nconsole.debug(2);\nconsole.error(3);\nlogger.log(4);\n",
				"bin/run.ts":    "console.log(1);\n",
				"src/a.test.ts": "console.log(1);\n",
			},
			want: []string{"src/a.ts:1", "src/a.ts:2"},
		},
		{
			name: "javascript and svelte",
			files: map[string]string{
				"src/b.js":     "console.log(1);\n",
				"src/c.svelte": "<script>\n  console.log(1);\n</script>\n",
			},
			want: []string{"src/b.js:1", "src/c.svelte:2"},
		},
		{
			name: "debugger statement",
			files: map[string]string{
				"src/e.ts":     "function run() {\n  debugger;\n}\n",
				"src/f.svelte": "<script>\n  debugger;\n</script>\n",
				"bin/g.ts":     "debugger;\n",
			},
			want: []string{"src/e.ts:2", "src/f.svelte:2"},
		},
		{
			name: "python print versus writer print",
			files: map[string]string{
				"pkg/a.py":        "print(1)\nprint(2, file=out)\nself.print(3)\nlog.info(4)\n",
				"pkg/__main__.py": "print(1)\n",
				"pkg/a_test.py":   "print(1)\n",
			},
			want: []string{"pkg/a.py:1"},
		},
		{
			name: "dev guard is a known false positive",
			files: map[string]string{
				"src/d.ts": "if (import.meta.env.DEV) {\n  console.log(1);\n}\n",
			},
			want: []string{"src/d.ts:2"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsOf(t, langfixture.Context(t, testCase.files))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = "import 'dart:developer';\nvoid run() {\n  print(1);\n  debugPrint(2);\n" +
		"  stdout.writeln(3);\n  debugger();\n}\n"
	ctx := dartfixture.Context(t, map[string]string{
		"lib/a.dart":       source,
		"bin/m.dart":       source,
		"test/a_test.dart": source,
		"lib/main.dart":    source + "void main() {\n  print(1);\n}\n",
	})
	want := []string{"lib/a.dart:3", "lib/a.dart:4", "lib/a.dart:6"}
	if got := spotsOf(t, ctx); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Generated(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{"src/g.ts": "console.log(1);\n"})
	ctx.ChangedFiles[0].Generated = true
	if got := spotsOf(t, ctx); len(got) != 0 {
		t.Fatalf("findings = %v, want none in generated code", got)
	}
}

func TestAnalyze_TestSupport(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"src/a.ts": "console.log(1);\n", "web/livetest/run.mjs": "console.log(1);\n",
	})
	if got := spotsOf(t, ctx); !slices.Equal(got, []string{"src/a.ts:1"}) {
		t.Fatalf("findings = %v", got)
	}
}

func TestAnalyze_OutputPaths(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{
		"src/a.ts":            "console.log(1);\n",
		"web/e2e/run.mjs":     "console.log(1);\n",
		"scripts/build.py":    "print(1)\n",
		"internal/cli/run.py": "print(1)\n",
		"tools/cmd/run.ts":    "console.log(1);\n",
		"pkg/scripted/run.py": "print(1)\n",
	})
	want := []string{"pkg/scripted/run.py:1", "src/a.ts:1"}
	if got := spotsOf(t, ctx); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Inert(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %v, want none without a cache", got)
	}
}
