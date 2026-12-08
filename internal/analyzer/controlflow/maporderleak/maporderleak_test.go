package maporderleak

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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

	const head = "package lib\n\nimport (\n\t\"sort\"\n\t\"strings\"\n)\n\n"
	testCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "returned unsorted",
			body: "func keys(m map[string]int) []string {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn out\n}\n",
			want: []string{"lib/a.go:10"},
		},
		{
			name: "sorted before the return",
			body: "func keys(m map[string]int) []string {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\tsort.Strings(out)\n" +
				"\treturn out\n}\n",
		},
		{
			name: "joined without a sort",
			body: "func label(m map[string]int) string {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n" +
				"\treturn strings.Join(out, \",\")\n}\n",
			want: []string{"lib/a.go:10"},
		},
		{
			name: "sum is order insensitive",
			body: "func total(m map[string]int) int {\n\tn := 0\n\tfor _, v := range m {\n" +
				"\t\tn += v\n\t}\n\treturn n\n}\n",
		},
		{
			name: "count and max are order insensitive",
			body: "func peak(m map[string]int) (int, int) {\n\tcount, best := 0, 0\n" +
				"\tfor _, v := range m {\n\t\tcount++\n\t\tbest = max(best, v)\n\t}\n" +
				"\treturn count, best\n}\n",
		},
		{
			name: "building another map is order insensitive",
			body: "func invert(m map[string]int) map[int][]string {\n\tout := map[int][]string{}\n" +
				"\tfor k, v := range m {\n\t\tout[v] = append(out[v], k)\n\t}\n\treturn out\n}\n",
		},
		{
			name: "collected but never leaked",
			body: "func size(m map[string]int) int {\n\tvar out []string\n" +
				"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn len(out)\n}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := goContext(t, map[string]string{"lib/a.go": head + testCase.body})
			if got := spotsOf(t, ctx); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_TestFilesExempt(t *testing.T) {
	t.Parallel()

	const body = "package lib\n\nfunc keys(m map[string]int) []string {\n\tvar out []string\n" +
		"\tfor k := range m {\n\t\tout = append(out, k)\n\t}\n\treturn out\n}\n"
	ctx := goContext(t, map[string]string{"lib/a_test.go": body, "lib/b.go": body})
	if got := spotsOf(t, ctx); !slices.Equal(got, []string{"lib/b.go:5"}) {
		t.Fatalf("findings = %v, want only lib/b.go:5", got)
	}
}

func TestAnalyze_Inert(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %v, want none without a cache", got)
	}
}

type loopProvider struct{ container syntax.Container }

func (provider loopProvider) Languages() []language.ID {
	return []language.ID{
		language.Python, language.TypeScript, language.JavaScript, language.Dart,
	}
}

func (provider loopProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := make(map[string]*syntax.File, len(corpus.Sources))
	for _, source := range corpus.Sources {
		files[source.Path] = &syntax.File{
			Path: source.Path,
			Caps: syntax.CapUnorderedLoops,
			UnorderedLoops: []syntax.UnorderedLoop{{
				Line: 3, EndLine: 5, Container: provider.container, Ranged: "items",
				Appends: []syntax.LoopAppend{{
					Target: "out", Leak: syntax.LeakReturn, LeakLine: 6,
				}},
			}},
		}
	}
	return files, nil
}

func TestAnalyze_LanguageFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		path      string
		container syntax.Container
		flagged   bool
	}{
		{name: "python dict is insertion ordered", path: "a.py", container: syntax.ContainerMap},
		{
			name:      "python set is unordered",
			path:      "a.py",
			container: syntax.ContainerSet,
			flagged:   true,
		},
		{name: "typescript map is insertion ordered", path: "a.ts", container: syntax.ContainerMap},
		{name: "typescript set is insertion ordered", path: "a.ts", container: syntax.ContainerSet},
		{name: "javascript map is insertion ordered", path: "a.js", container: syntax.ContainerMap},
		{name: "dart default map is linked", path: "a.dart", container: syntax.ContainerMap},
		{name: "dart default set is linked", path: "a.dart", container: syntax.ContainerSet},
		{
			name:      "dart HashMap is unordered",
			path:      "a.dart",
			container: syntax.ContainerHashMap,
			flagged:   true,
		},
		{
			name:      "dart HashSet is unordered",
			path:      "a.dart",
			container: syntax.ContainerHashSet,
			flagged:   true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := &pass.Context{
				Syntax: syntax.NewCache(
					[]syntax.Provider{loopProvider{container: testCase.container}},
					syntax.Corpus{
						Sources: []syntax.Source{{Path: "lib/" + testCase.path}},
						Read:    func(string) ([]byte, bool) { return nil, true },
						Module:  func() string { return "" },
					},
				),
				ChangedFiles: []pass.FileChange{
					{
						Path:      "lib/" + testCase.path,
						Extension: "." + strings.Split(testCase.path, ".")[1],
					},
				},
			}
			got := spotsOf(t, ctx)
			if flagged := len(got) == 1; flagged != testCase.flagged {
				t.Fatalf("findings = %v, flagged want %t", got, testCase.flagged)
			}
		})
	}
}
