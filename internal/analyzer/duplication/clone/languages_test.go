package clone

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type fixtureKind uint8

const (
	fixtureGo fixtureKind = iota
	fixtureScript
	fixtureDart
	fixtureMixed
)

type languageCase struct {
	name  string
	kind  fixtureKind
	files map[string]string
	want  []string
}

func goCopiesOf(body string, names ...string) map[string]string {
	files := make(map[string]string, len(names))
	for _, name := range names {
		files[name+"/"+name+".go"] = "package " + name + "\n\n" + body
	}
	return files
}

func goTestCopiesOf(body string, names ...string) map[string]string {
	files := make(map[string]string, len(names))
	for _, name := range names {
		files[name+"/"+name+"_test.go"] = "package " + name + "\n\n" + body
	}
	return files
}

func repeatedFiles(paths []string, content string) map[string]string {
	files := make(map[string]string, len(paths))
	for _, path := range paths {
		files[path] = content
	}
	return files
}

func mixedContext(t *testing.T, files map[string]string) *pass.Context {
	t.Helper()

	tsFiles := map[string]string{}
	for path, content := range files {
		if strings.HasSuffix(path, ".ts") || strings.HasSuffix(path, ".js") {
			tsFiles[path] = content
		}
	}
	dartCtx := dartfixture.Context(t, files)
	tsCtx := langfixture.Context(t, tsFiles)
	dartCtx.Syntax = syntax.Join(dartCtx.Syntax, tsCtx.Syntax)
	return dartCtx
}

func spotsFor(t *testing.T, kind fixtureKind, files map[string]string) []string {
	t.Helper()

	var ctx *pass.Context
	switch kind {
	case fixtureGo:
		ctx = goContext(files)
	case fixtureScript:
		ctx = langfixture.Context(t, files)
	case fixtureDart:
		ctx = dartfixture.Context(t, files)
	case fixtureMixed:
		ctx = mixedContext(t, files)
	}
	return langfixture.Spots(NewAnalyzer().Analyze(ctx))
}

func TestAnalyze_ReadsEveryLanguage(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(
		dartLanguageCases(), goLanguageCases(), scriptLanguageCases(), mixedLanguageCases(),
	)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsFor(t, testCase.kind, testCase.files)
			if strings.Join(got, ",") != strings.Join(testCase.want, ",") {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func dartLanguageCases() []languageCase {
	const (
		dartText = "String? _text(Object? raw) => raw is String && " +
			"raw.isNotEmpty ? raw : null;\n"
		dartNow  = "DateTime _systemNow() => DateTime.now().toUtc();\n"
		dartLoad = "Future<RouteResult> load(RouteContext context) => panel.load(context);\n"
		method   = "class Box {\n  String label(int value) {\n" +
			"    final text = value.toString();\n    return 'name ' + text;\n  }\n}\n"
	)
	return []languageCase{
		{
			name: "Dart value helper in three files", kind: fixtureDart,
			files: repeatedFiles([]string{"lib/a.dart", "lib/b.dart", "lib/sub/c.dart"}, dartText),
			want:  []string{"lib/a.dart:1", "lib/b.dart:1", "lib/sub/c.dart:1"},
		},
		{
			name: "Dart short helper is below the word floor", kind: fixtureDart,
			files: repeatedFiles([]string{"lib/a.dart", "lib/b.dart"}, dartNow),
		},
		{
			name: "Dart load is dictated by the route file", kind: fixtureDart,
			files: repeatedFiles(
				[]string{"lib/aa/+page.server.dart", "lib/bb/+page.server.dart"}, dartLoad,
			),
		},
		{
			name: "Dart methods are skipped", kind: fixtureDart,
			files: repeatedFiles([]string{"lib/a.dart", "lib/b.dart"}, method),
		},
	}
}

func goLanguageCases() []languageCase {
	const (
		digit  = "func isDigit(char byte) bool { return char >= '0' && char <= '9' }\n"
		config = "import \"example.com/%s/config\"\n\nfunc loadConfig(path string) string " +
			"{ return config.Load(path) }\n"
		testMain = "func TestMain(m *testing.M) {\n\tos.Exit(m.Run())\n}\n"
		gitIn    = "func gitIn(value string) string { return \"git \" + value + \" done\" }\n"
	)
	return []languageCase{
		{
			name: "Go digit check in two packages", kind: fixtureGo,
			files: goCopiesOf(digit, "aa", "bb"),
			want:  []string{"aa/aa.go:3", "bb/bb.go:3"},
		},
		{
			name: "Go platform files share one package", kind: fixtureGo,
			files: map[string]string{
				"pkg/a_linux.go": "package pkg\n\n" + digit,
				"pkg/a_other.go": "package pkg\n\n" + digit,
			},
		},
		{
			name: "Go New uses its own package names", kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": "package aa\n\ntype Analyzer struct{ schema string }\n\n" +
					"func schema() string { return \"aa\" }\n\n" +
					"func New() *Analyzer { return &Analyzer{schema: schema()} }\n",
				"bb/bb.go": "package bb\n\ntype Analyzer struct{ schema string }\n\n" +
					"func schema() string { return \"bb\" }\n\n" +
					"func New() *Analyzer { return &Analyzer{schema: schema()} }\n",
			},
		},
		{
			name: "Go config alias resolves to different modules", kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": "package aa\n\n" + strings.ReplaceAll(config, "%s", "aa"),
				"bb/bb.go": "package bb\n\n" + strings.ReplaceAll(config, "%s", "bb"),
			},
		},
		{
			name: "Go TestMain is skipped in ten packages", kind: fixtureGo,
			files: goTestCopiesOf(
				testMain, "aa", "bb", "cc", "dd", "ee", "ff", "gg", "hh", "ii", "jj",
			),
		},
		{
			name: "Go test helper in two packages is quiet", kind: fixtureGo,
			files: goTestCopiesOf(gitIn, "aa", "bb"),
		},
		{
			name: "Go test helper in three packages is flagged", kind: fixtureGo,
			files: goTestCopiesOf(gitIn, "aa", "bb", "cc"),
			want:  []string{"aa/aa_test.go:3", "bb/bb_test.go:3", "cc/cc_test.go:3"},
		},
		{
			name: "Go production and test copies stay apart", kind: fixtureGo,
			files: map[string]string{
				"prod/prod.go":  packageGo("prod", gitIn),
				"aa/aa_test.go": "package aa\n\n" + gitIn,
				"bb/bb_test.go": "package bb\n\n" + gitIn,
			},
		},
		{
			name: "same body with different comments is a copy", kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": packageGo("aa", "func label(value int) string {\n\t// first\n"+
					"\treturn string(rune(value))\n}\n"),
				"bb/bb.go": packageGo("bb", "func label(value int) string {\n\t// second\n"+
					"\treturn string(rune(value))\n}\n"),
			},
			want: []string{"aa/aa.go:3", "bb/bb.go:3"},
		},
		{
			name: "same body with one different literal is not a copy", kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": packageGo("aa", "func label(value int) string {\n"+
					"\tif value > 0 {\n\t\treturn \"alpha\"\n\t}\n\treturn \"beta\"\n}\n"),
				"bb/bb.go": packageGo("bb", "func label(value int) string {\n"+
					"\tif value > 0 {\n\t\treturn \"gamma\"\n\t}\n\treturn \"beta\"\n}\n"),
			},
		},
		{
			name: "directive comment is blanked before measuring", kind: fixtureGo,
			files: goCopiesOf("func eightWords(value bool) bool {\n"+
				"\t//nolint:gosec // don't\n\treturn value || false\n}\n", "aa", "bb"),
			want: []string{"aa/aa.go:3", "bb/bb.go:3"},
		},
		{
			name: "directive comment does not raise the size", kind: fixtureGo,
			files: goCopiesOf("func sevenWords(value bool) bool {\n"+
				"\t//nolint:gosec // don't\n\treturn value\n}\n", "aa", "bb"),
		},
	}
}

func scriptLanguageCases() []languageCase {
	const (
		pyText = "def as_text(raw):\n" +
			"    return raw if isinstance(raw, str) and raw else None\n"
		pyMethod = "class Box:\n    def to_dict(self):\n        return {'value': self.value}\n"
		script   = "const same = (left, right) => " +
			"JSON.stringify(left) === JSON.stringify(right);\n"
		jsProp = "const box = { same: (left, right) => JSON.stringify(left) === " +
			"JSON.stringify(right) };\n"
		svelteEnter = "<script lang=\"ts\">\n  function holdEnter(event: KeyboardEvent): void {\n" +
			"    if (event.key === 'Enter') event.preventDefault();\n  }\n</script>\n"
	)
	return []languageCase{
		{
			name: "Python helper in two files", kind: fixtureScript,
			files: repeatedFiles([]string{"aa/a.py", "bb/b.py"}, pyText),
			want:  []string{"aa/a.py:1", "bb/b.py:1"},
		},
		{
			name: "Python methods are skipped", kind: fixtureScript,
			files: repeatedFiles([]string{"aa/a.py", "bb/b.py"}, pyMethod),
		},
		{
			name: "TypeScript arrow in two files", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.ts", "src/b.ts"}, script),
			want:  []string{"src/a.ts:1", "src/b.ts:1"},
		},
		{
			name: "JavaScript arrow in two files", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.js", "src/b.js"}, script),
			want:  []string{"src/a.js:1", "src/b.js:1"},
		},
		{
			name: "JavaScript object property is not top level", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.js", "src/b.js"}, jsProp),
		},
		{
			name: "SvelteKit verb is dictated by the server file", kind: fixtureScript,
			files: repeatedFiles(
				[]string{"src/routes/a/+server.ts", "src/routes/b/+server.ts"}, routeFunc("GET"),
			),
		},
		{
			name: "SvelteKit handle is dictated by the hooks file", kind: fixtureScript,
			files: repeatedFiles(
				[]string{"apps/a/src/hooks.server.ts", "apps/b/src/hooks.server.ts"},
				routeFunc("handle"),
			),
		},
		{
			name: "SvelteKit verb in a plain file is a copy", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.ts", "src/b.ts"}, routeFunc("GET")),
			want:  []string{"src/a.ts:1", "src/b.ts:1"},
		},
		{
			name: "Svelte handler in two components", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.svelte", "src/b.svelte"}, svelteEnter),
			want:  []string{"src/a.svelte:2", "src/b.svelte:2"},
		},
		{
			name: "Svelte submit uses its own state", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.svelte", "src/b.svelte"},
				"<script lang=\"ts\">\n  let element;\n  async function submit() {\n"+
					"    await tick();\n    element?.requestSubmit();\n  }\n</script>\n"),
		},
		{
			name: "Svelte state expression is not a function", kind: fixtureScript,
			files: repeatedFiles([]string{"src/a.svelte", "src/b.svelte"},
				"<script lang=\"ts\">\n  let values = $state(untrack(() => "+
					"({ ...rejection?.values })));\n</script>\n"),
		},
	}
}

func mixedLanguageCases() []languageCase {
	return []languageCase{
		{
			name: "TypeScript and Dart are never compared", kind: fixtureMixed,
			files: map[string]string{
				"lib/a.dart": "int twice(int value) { return value * 2; }\n",
				"src/b.ts":   "function twice(value: number): number { return value * 2; }\n",
			},
		},
	}
}

func packageGo(name, body string) string {
	return "package " + name + "\n\n" + body
}

func routeFunc(name string) string {
	return "export function " + name + "(event: unknown, extra: string) " +
		"{ return { event, extra, now: Date.now() }; }\n"
}
