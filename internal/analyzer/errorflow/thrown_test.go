package errorflow

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func thrownRun(t *testing.T, contents map[string]string, params pass.ParamSet) []finding.Finding {
	t.Helper()

	ctx := langfixture.Context(t, contents)
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	return NewAnalyzer().Analyze(ctx)
}

func described(hits []finding.Finding) []string {
	out := make([]string, 0, len(hits))
	for _, hit := range hits {
		out = append(out, fmt.Sprintf(
			"%s:%d %s %s: %s", hit.File, hit.Line, hit.AnalyzerID, hit.Severity, hit.Message,
		))
	}
	slices.Sort(out)
	return out
}

func thrownWarning(path string, line int, class string) string {
	return fmt.Sprintf(
		"%s:%d error-flow/thrown warning: throws %s where the caller cannot see it",
		path, line, class,
	)
}

func thrownHint(path string, line int, class string) string {
	return fmt.Sprintf(
		"%s:%d error-flow/thrown-hint reminder: throws %s where the caller cannot see it",
		path, line, class,
	)
}

func TestAnalyze_ThrownError(t *testing.T) {
	t.Parallel()

	const script = "export function take(id: string) {\n" +
		"  if (!id) throw new UnknownCallError(id);\n" +
		"  if (!page) throw new Error('page is not ready');\n" +
		"  try { return parse(id); } catch (cause) { throw new BadCallError({ cause }); }\n" +
		"}\n"
	testCases := []struct {
		name string
		path string
		text string
		want []string
	}{
		{
			name: "typescript specific warns and generic reminds",
			path: "src/a.ts",
			text: script,
			want: []string{
				thrownWarning("src/a.ts", 2, "UnknownCallError"),
				thrownHint("src/a.ts", 3, "a plain Error"),
				thrownWarning("src/a.ts", 4, "BadCallError"),
			},
		},
		{
			name: "javascript specific warns",
			path: "src/a.js",
			text: "function take(id) {\n  throw new UnknownCallError(id);\n}\n",
			want: []string{thrownWarning("src/a.js", 2, "UnknownCallError")},
		},
		{
			name: "svelte function in the script warns",
			path: "src/a.svelte",
			text: "<script lang=\"ts\">\n  function take() {\n    throw new GoneError();\n  }\n</script>\n",
			want: []string{thrownWarning("src/a.svelte", 3, "GoneError")},
		},
		{
			name: "python reminds for a specific and a generic error",
			path: "app/a.py",
			text: "def load(key):\n    raise UserNotFound(key)\n\n\ndef check(key):\n" +
				"    raise ValueError('bad key')\n",
			want: []string{
				thrownHint("app/a.py", 2, "UserNotFound"),
				thrownHint("app/a.py", 6, "a plain ValueError"),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			found := thrownRun(t, map[string]string{testCase.path: testCase.text}, nil)
			want := slices.Sorted(slices.Values(testCase.want))
			if got := described(found); !slices.Equal(got, want) {
				t.Fatalf("findings = %q, want %q", got, want)
			}
		})
	}
}

func TestAnalyze_ThrownErrorFix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		text string
		want string
	}{
		{
			name: "typescript names the tuple and slash tags",
			path: "a.ts",
			text: "function f() {\n  throw new GoneError();\n}\n",
			want: "return it, `return [null, error]` or only the error when there is no value, and let " +
				"the caller check; if only a bug gets here tag the line above " +
				"`// panic: <why>`, if a library demands the throw " +
				"`// framework: <contract>`",
		},
		{
			name: "python names the pair and hash tags",
			path: "a.py",
			text: "def f():\n    raise GoneError()\n",
			want: "return it, `return None, error` or only the error when there is no value, and let " +
				"the caller check; if only a bug gets here tag the line above " +
				"`# panic: <why>`, if a library demands the throw " +
				"`# framework: <contract>`",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			found := thrownRun(t, map[string]string{testCase.path: testCase.text}, nil)
			if len(found) != 1 || found[0].Suggestion != testCase.want {
				t.Fatalf("findings = %+v, want one with fix %q", found, testCase.want)
			}
		})
	}
}

func dartThrow(class string, grade syntax.ThrowGrade) map[string]fixture {
	return map[string]fixture{"lib/a.dart": {
		text: "User f() {\n  throw NotFoundException();\n}\n",
		file: &syntax.File{
			Language: language.Dart,
			Functions: []syntax.Function{
				{Name: "f", Kind: syntax.FuncFunction, Line: 1, BodyEnd: 3},
			},
			Throws: []syntax.Throw{
				{Line: 2, Kind: syntax.ThrowRaise, Type: class, Grade: grade},
			},
		},
	}}
}

func TestAnalyze_ThrownErrorByLanguage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "dart reminds by default",
			want: []string{thrownHint("lib/a.dart", 2, "NotFoundException")},
		},
		{
			name:   "dart warns when listed",
			params: pass.ParamSet{"warn_languages": []any{"dart"}},
			want:   []string{thrownWarning("lib/a.dart", 2, "NotFoundException")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := dartThrow("NotFoundException", syntax.ThrowSpecific)
			got := described(NewAnalyzer().Analyze(contextOf(files, testCase.params)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_ThrownErrorSilent(t *testing.T) {
	t.Parallel()

	const control = "export function control() {\n  throw new GoneError();\n}\n"
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "constructor",
			files: map[string]string{"a.ts": "class S {\n  constructor(n: number) {\n" +
				"    if (n < 1) throw new SizeError();\n  }\n}\n" + control},
			want: []string{thrownWarning("a.ts", 7, "GoneError")},
		},
		{
			name: "override and a closure inside it",
			files: map[string]string{"a.ts": "class L extends B {\n  override read() {\n" +
				"    items.map(() => { throw new ReadError(); });\n    throw new ReadError();\n" +
				"  }\n}\n" + control},
			want: []string{thrownWarning("a.ts", 8, "GoneError")},
		},
		{
			name: "loose module code",
			files: map[string]string{"a.ts": "if (!process.env.HOME) throw new ConfigError();\n" +
				control},
			want: []string{thrownWarning("a.ts", 3, "GoneError")},
		},
		{
			name: "tags on the line and above",
			files: map[string]string{"a.ts": "function f(x) {\n  // panic: closed union\n" +
				"  throw new UnknownPresence(x);\n  throw new OtherError(); // framework: kit\n}\n" +
				control},
			want: []string{thrownWarning("a.ts", 7, "GoneError")},
		},
		{
			name: "test file",
			files: map[string]string{
				"a.test.ts": "function f() {\n  throw new GoneError();\n}\n", "a.ts": control,
			},
			want: []string{thrownWarning("a.ts", 2, "GoneError")},
		},
		{
			name: "entry file",
			files: map[string]string{
				"bin/run.ts": "function f() {\n  throw new GoneError();\n}\n", "a.ts": control,
			},
			want: []string{thrownWarning("a.ts", 2, "GoneError")},
		},
		{
			name: "setter and a closure inside it",
			files: map[string]string{"a.ts": "class S {\n  set size(n: number) {\n" +
				"    items.map(() => { throw new SizeError(); });\n    throw new SizeError();\n" +
				"  }\n}\n" + control},
			want: []string{thrownWarning("a.ts", 8, "GoneError")},
		},
		{
			name: "bug class",
			files: map[string]string{"a.py": "def f():\n    raise NotImplementedError\n\n\n" +
				"def g():\n    raise GoneError()\n"},
			want: []string{thrownHint("a.py", 6, "GoneError")},
		},
		{
			name: "no class to judge",
			files: map[string]string{"a.ts": "function f(err) {\n  throw err;\n  error(404);\n" +
				"  this.error('x');\n}\n" + control},
			want: []string{thrownWarning("a.ts", 7, "GoneError")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := described(thrownRun(t, testCase.files, nil))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_ThrownErrorExtensions(t *testing.T) {
	t.Parallel()

	const text = "export function f() {\n  throw new GoneError();\n}\n"
	contents := map[string]string{
		"a.cjs": text, "a.cts": text, "a.jsx": text, "a.mjs": text, "a.mts": text, "a.tsx": text,
	}
	testCases := []struct {
		name   string
		params pass.ParamSet
		want   []string
	}{
		{
			name: "every script extension is read by default",
			want: []string{
				thrownWarning("a.cjs", 2, "GoneError"), thrownWarning("a.cts", 2, "GoneError"),
				thrownWarning("a.jsx", 2, "GoneError"), thrownWarning("a.mjs", 2, "GoneError"),
				thrownWarning("a.mts", 2, "GoneError"), thrownWarning("a.tsx", 2, "GoneError"),
			},
		},
		{
			name:   "a configured list still decides",
			params: pass.ParamSet{"extensions": []any{".tsx"}},
			want:   []string{thrownWarning("a.tsx", 2, "GoneError")},
		},
		{
			name:   "edges keep the short default",
			params: pass.ParamSet{"edges": []any{}},
			want:   []string{},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := described(thrownRun(t, contents, testCase.params))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_ThrownErrorWithEdges(t *testing.T) {
	t.Parallel()

	contents := map[string]string{"a.ts": "function f() {\n  throw new GoneError();\n}\n"}
	want := []string{"a.ts:2 error-flow/throw warning: throw without a tag"}
	got := described(thrownRun(t, contents, pass.ParamSet{"edges": []any{}}))
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
}

func TestAnalyze_ThrownHintIsReminder(t *testing.T) {
	t.Parallel()

	found := thrownRun(t, map[string]string{
		"a.ts": "function f() {\n  throw new Error('x');\n}\n",
	}, nil)
	if len(found) != 1 || !found[0].IsReminder || found[0].IsJudged() {
		t.Fatalf("findings = %+v, want one unjudged reminder", found)
	}
}
