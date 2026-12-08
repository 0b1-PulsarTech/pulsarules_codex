package typeescape

import (
	"maps"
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

func run(ctx *pass.Context, params map[string]any) []string {
	withChecks := map[string]any{"checks": []any{"untyped", "cast"}}
	maps.Copy(withChecks, params)
	return runDefault(ctx, withChecks)
}

func runDefault(ctx *pass.Context, params map[string]any) []string {
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	hits := NewAnalyzer().Analyze(ctx)
	spots := make([]string, 0, len(hits))
	for _, hit := range hits {
		spots = append(spots, hit.File+":"+lineText(hit.Line)+" "+checkOf(hit.Message))
	}
	slices.Sort(spots)
	return spots
}

func checkOf(message string) string {
	name, _, _ := strings.Cut(message, ":")
	return name
}

func lineText(line int) string {
	return string(rune('0' + line))
}

func TestAnalyze_Go(t *testing.T) {
	t.Parallel()

	const body = "package lib\n\nfunc load(raw any) {}\n\ntype Box struct{ Items []any }\n\n" +
		"func keys[T any](items []T) {\n\tvar local any\n\t_ = local\n\t_ = items.(string)\n}\n"
	ctx := goContext(t, map[string]string{
		"lib/a.go":                body,
		"internal/transport/a.go": body,
		"lib/a_test.go":           body,
		"lib/testutil/helper.go":  body,
	})
	want := []string{"lib/a.go:3 untyped-annotation", "lib/a.go:5 untyped-annotation"}
	if got := run(ctx, nil); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Scripts(t *testing.T) {
	t.Parallel()

	testCases := []scriptCase{
		{
			name: "typescript any and casts",
			files: map[string]string{
				"src/a.ts": "let a: any = 1;\nconst b = a as User;\nconst c = [1] as const;\n" +
					"const d = { x: 1 } satisfies Cfg;\nconst e = a as unknown;\n",
			},
			want: []string{"src/a.ts:1 untyped-annotation", "src/a.ts:2 unchecked-cast"},
		},
		{
			name: "svelte script",
			files: map[string]string{
				"src/A.svelte": "<script lang=\"ts\">\n  let a: any = 1;\n  const b = a as User;\n</script>\n",
			},
			want: []string{"src/A.svelte:2 untyped-annotation", "src/A.svelte:3 unchecked-cast"},
		},
		{
			name: "boundary paths and tests are exempt",
			files: map[string]string{
				"src/lib/server/api.ts":     "const a = x as User;\n",
				"src/transport/client.ts":   "let a: any = 1;\n",
				"src/a.test.ts":             "const a = x as User;\n",
				"web/livetest/run.mjs":      "const a = 1;\n",
				"src/lib/domain/order.ts":   "const a = x as User;\n",
				"src/client/crm.ts":         "const a = x as User;\n",
				"src/lib/order_wire.ts":     "const a = x as User;\n",
				"src/routes/+server.ts":     "const a = x as User;\n",
				"src/routes/page.server.ts": "const a = x as User;\n",
			},
			want: []string{"src/lib/domain/order.ts:1 unchecked-cast"},
		},
		{
			name: "decoded and DOM operands are boundary narrowing",
			files: map[string]string{
				"src/a.ts": "const a = JSON.parse(raw) as Body;\nconst b = (await res.json()) as Body;\n" +
					"const c = event.target as HTMLInputElement;\nconst d = other as Body;\n",
			},
			want: []string{"src/a.ts:4 unchecked-cast"},
		},
		{
			name: "python any and cast",
			files: map[string]string{
				"pkg/a.py": "def load(raw: Any) -> User:\n    return cast(User, raw)\n",
				"pkg/b.py": "def load(raw: object) -> str:\n    return json_loads(raw)\n",
				"pkg/c.py": "user = cast(User, json.loads(raw))\n",
			},
			want: []string{"pkg/a.py:1 untyped-annotation", "pkg/a.py:2 unchecked-cast"},
		},
	}
	runScriptCases(t, testCases)
}

func TestAnalyze_Params(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{
		{
			name:   "checks parameter selects the checks",
			files:  map[string]string{"src/a.ts": "let a: any = 1;\nconst b = a as User;\n"},
			params: map[string]any{"checks": []any{"cast"}},
			want:   []string{"src/a.ts:2 unchecked-cast"},
		},
		{
			name:   "boundary paths override",
			files:  map[string]string{"src/lib/server/api.ts": "const a = x as User;\n"},
			params: map[string]any{"boundary_paths": []any{"**/wire/**"}},
			want:   []string{"src/lib/server/api.ts:1 unchecked-cast"},
		},
	})
}

type scriptCase struct {
	name   string
	files  map[string]string
	params map[string]any
	want   []string
}

func runScriptCases(t *testing.T, testCases []scriptCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := run(langfixture.Context(t, testCase.files), testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = "dynamic parse(Object raw) {\n  final map = raw as Map<String, Object?>;\n" +
		"  final user = jsonDecode(text) as User;\n  return map;\n}\n"
	ctx := dartfixture.Context(t, map[string]string{
		"lib/src/a.dart":      source,
		"lib/src/http/b.dart": source,
		"test/a_test.dart":    source,
	})
	want := []string{"lib/src/a.dart:1 untyped-annotation", "lib/src/a.dart:2 unchecked-cast"}
	if got := run(ctx, nil); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Generated(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{"src/g.ts": "let a: any = 1;\n"})
	ctx.ChangedFiles[0].Generated = true
	if got := run(ctx, nil); len(got) != 0 {
		t.Fatalf("findings = %v, want none in generated code", got)
	}
}

func TestAnalyze_Inert(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %v, want none without a cache", got)
	}
}

func TestAnalyze_DefaultChecks(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(
		t,
		map[string]string{"src/a.ts": "let a: any = 1;\nconst b = a as User;\n"},
	)
	want := []string{"src/a.ts:2 unchecked-cast"}
	if got := runDefault(ctx, nil); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want only the cast check by default", got)
	}
}

func TestAnalyze_DecodeSites(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{
		{
			name: "function taking unknown narrows once",
			files: map[string]string{
				"src/a.ts": "function parse(raw: unknown): User {\n  return raw as User;\n}\n" +
					"function plain(raw: string): User {\n  return raw as User;\n}\n",
			},
			want: []string{"src/a.ts:5 unchecked-cast"},
		},
		{
			name: "DOM globals are the platform boundary",
			files: map[string]string{
				"src/a.ts": "const a = (window as Host).FB;\nconst b = navigator as Probe;\n" +
					"const c = (performance.getEntriesByType('x')) as Entry[];\nconst d = other as Host;\n",
			},
			want: []string{"src/a.ts:4 unchecked-cast"},
		},
	})
}

func TestAnalyze_DartDecodeSites(t *testing.T) {
	t.Parallel()

	const source = "Row fromMap(Map<String, Object?> input) {\n  return Row(input['a']! as String);\n}\n" +
		"Row plain(Row input) {\n  return input as Row;\n}\n"
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	want := []string{"lib/src/a.dart:5 unchecked-cast"}
	if got := run(ctx, nil); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_GoFixtureAndPorts(t *testing.T) {
	t.Parallel()

	const body = "package lib\n\nfunc load(raw any) {}\n"
	ctx := goContext(t, map[string]string{
		"lib/a.go":               body,
		"apps/svc/grpcport/a.go": body,
		"cmd/dbseed/rows/a.go":   body,
		"internal/devseed/b.go":  body,
	})
	if got := run(ctx, nil); !slices.Equal(got, []string{"lib/a.go:3 untyped-annotation"}) {
		t.Fatalf("findings = %v, want only lib/a.go", got)
	}
}

func TestAnalyze_KeyReads(t *testing.T) {
	t.Parallel()

	runScriptCases(t, []scriptCase{
		{
			name: "reading a field out of a record narrows it",
			files: map[string]string{
				"src/a.ts": "const a = row['name'] as string;\nconst b = row.name as string;\n" +
					"const c = rows[0] as Row;\n",
			},
			want: []string{"src/a.ts:2 unchecked-cast", "src/a.ts:3 unchecked-cast"},
		},
	})
}

func TestAnalyze_DartKeyReads(t *testing.T) {
	t.Parallel()

	const source = "String run(Row row) {\n  final a = row['name']! as String;\n" +
		"  final b = row.name as String;\n  return a + b;\n}\n"
	ctx := dartfixture.Context(t, map[string]string{"lib/src/a.dart": source})
	if got := run(ctx, nil); !slices.Equal(got, []string{"lib/src/a.dart:3 unchecked-cast"}) {
		t.Fatalf("findings = %v, want only the property cast", got)
	}
}
