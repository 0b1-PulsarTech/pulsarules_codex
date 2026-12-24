package nolint

import (
	"maps"
	"path"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestSuppressedRules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		lang          language.ID
		body          string
		wantDirective string
		want          []string
	}{
		{"dart list", language.Dart, "ignore: a, b", "ignore", []string{"a", "b"}},
		{"dart file wide", language.Dart, "ignore_for_file: a", "ignore", []string{"a"}},
		{"noqa after prose", language.Python, "x # noqa: E501 # why", "noqa", []string{"E501"}},
		{"bare noqa", language.Python, "noqa", "", nil},
		{"other language", language.Java, "eslint-disable a", "", nil},
		{
			"eslint list", language.TypeScript, "eslint-disable a,\n b/c -- why, d",
			"eslint-disable",
			[]string{"a", "b/c"},
		},
		{
			"eslint without reason",
			language.Svelte,
			"eslint-disable-line a",
			"eslint-disable-line",
			[]string{"a"},
		},
		{
			"biome",
			language.JavaScript,
			"biome-ignore lint/a/b: c",
			"biome-ignore",
			[]string{"lint/a/b"},
		},
		{"longer word", language.JavaScript, "eslint-disabled a", "", nil},
		{
			"svelte codes and prose", language.Svelte, "svelte-ignore a_b c-d, e_f because g_h",
			"svelte-ignore",
			[]string{"a_b", "c-d", "e_f"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			directive, got := suppressedRules(testCase.lang, testCase.body)
			if directive != testCase.wantDirective || !slices.Equal(got, testCase.want) {
				t.Errorf(
					"got %q %v, want %q %v",
					directive,
					got,
					testCase.wantDirective,
					testCase.want,
				)
			}
		})
	}
}

func TestRuffOff(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, candidate, content string
		want                     []string
		wantConfig               bool
	}{
		{"top level ignore", "ruff.toml", "ignore = [\"A1\"]\n", []string{"A1"}, true},
		{"top level extend", "ruff.toml", "extend-ignore = [\"A1\"]\n", []string{"A1"}, true},
		{"lint ignore", "ruff.toml", "[lint]\nignore = [\"A1\"]\n", []string{"A1"}, true},
		{"lint extend", "ruff.toml", "[lint]\nextend-ignore = [\"A1\"]\n", []string{"A1"}, true},
		{
			"lint extend replaces the top one", "ruff.toml",
			"extend-ignore = [\"A1\"]\n[lint]\nextend-ignore = [\"B2\"]\n",
			[]string{"B2"},
			true,
		},
		{
			"pyproject table", "pkg/pyproject.toml",
			"[tool.ruff.lint]\nignore = [\"A1\"]\n",
			[]string{"A1"},
			true,
		},
		{"pyproject without ruff", "pyproject.toml", "[project]\nname = \"x\"\n", nil, false},
		{"broken toml", "ruff.toml", "ignore = [", nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			off, isConfig := ruffOff(testCase.candidate, []byte(testCase.content))
			got := slices.Sorted(maps.Keys(off))
			if isConfig != testCase.wantConfig || !slices.Equal(got, testCase.want) {
				t.Errorf("got %v %v, want %v %v", got, isConfig, testCase.want, testCase.wantConfig)
			}
		})
	}
}

func TestRulesTurnedOff(t *testing.T) {
	t.Parallel()

	const ignore = "ignore = [\"A1\"]\n"
	testCases := []struct {
		name  string
		files []string
		want  string
	}{
		{"dot ruff wins", []string{".ruff.toml", "ruff.toml", "pyproject.toml"}, ".ruff.toml"},
		{"ruff beats pyproject", []string{"ruff.toml", "pyproject.toml"}, "ruff.toml"},
		{
			"nearest directory wins",
			[]string{"pkg/pyproject.toml", ".ruff.toml"},
			"pkg/pyproject.toml",
		},
		{"no config", nil, ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for _, name := range testCase.files {
				content := ignore
				if path.Base(name) == "pyproject.toml" {
					content = "[tool.ruff]\n" + ignore
				}
				writeFile(t, filepath.Join(dir, name), content)
			}
			files := source.NewProvider(dir, source.SkipSet{})
			got := rulesTurnedOff(files, dir, language.Python, "pkg/a.py")("A1")
			if got != testCase.want {
				t.Errorf("path = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyzer_Analyze_JSTools(t *testing.T) {
	t.Parallel()

	const (
		biomeOff  = `{"linter":{"rules":{"suspicious":{"noDebugger":"off"}}}}`
		eslintOff = "export default [{ rules: { 'no-console': 'off' } }];\n"
		svelteOff = "export default { compilerOptions: { " +
			"warningFilter: (w) => !w.code.startsWith('a11y_') } };\n"
	)
	biomeLine := func(line string) sourceFile {
		return sourceFile{"a.ts", line + "\ndebugger;\n"}
	}
	testCases := []struct {
		name  string
		files []sourceFile
		want  []string
	}{
		{
			"biome rule off",
			[]sourceFile{
				{"biome.json", biomeOff},
				biomeLine("// biome-ignore lint/suspicious/noDebugger: probe"),
			},
			[]string{
				"biome-ignore lint/suspicious/noDebugger silences nothing: " +
					"lint/suspicious/noDebugger is turned off in biome.json",
			},
		},
		{
			"biome ignore of a whole file and of an argument",
			[]sourceFile{
				{"biome.json", biomeOff},
				biomeLine(
					"// biome-ignore-all lint/suspicious/noDebugger(x) lint/style/useConst: probe",
				),
			},
			[]string{
				"biome-ignore-all lint/suspicious/noDebugger silences nothing: " +
					"lint/suspicious/noDebugger is turned off in biome.json",
			},
		},
		{
			"biome rule named after the reason",
			[]sourceFile{
				{"biome.json", biomeOff},
				biomeLine("// biome-ignore format: unlike lint/suspicious/noDebugger"),
			},
			nil,
		},
		{
			"eslint rules off, each form of the directive",
			[]sourceFile{
				{"eslint.config.js", eslintOff},
				{"a.js", "// eslint-disable-next-line no-console, eqeqeq -- probe\nrun();\n" +
					"run(); // eslint-disable-line no-console -- probe\n" +
					"/* eslint-disable no-console, no-console -- probe */\n"},
			},
			[]string{
				"eslint-disable-next-line no-console silences nothing: " +
					"no-console is turned off in eslint.config.js",
				"eslint-disable-line no-console silences nothing: " +
					"no-console is turned off in eslint.config.js",
				"eslint-disable no-console silences nothing: " +
					"no-console is turned off in eslint.config.js",
			},
		},
		{
			"eslint rule turned on by a comment of the file",
			[]sourceFile{
				{"eslint.config.js", eslintOff},
				{"a.js", "/* eslint no-console: error */\n" +
					"// eslint-disable-next-line no-console -- probe\nrun();\n"},
			},
			nil,
		},
		{
			"svelte code the config drops, in markup and in script",
			[]sourceFile{
				{"svelte.config.js", svelteOff},
				{"A.svelte", "<script>\n\t// probe\n\t// svelte-ignore state_referenced_locally\n" +
					"\tlet a = b;\n</script>\n" +
					"<!-- probe -->\n" +
					"<!-- svelte-ignore a11y_autofocus, a11y-media_x (unlike a11y_kept) -->\n<input />\n"},
			},
			[]string{
				"svelte-ignore a11y_autofocus silences nothing: " +
					"a11y_autofocus is turned off in svelte.config.js",
				"svelte-ignore a11y-media_x silences nothing: " +
					"a11y-media_x is turned off in svelte.config.js",
			},
		},
		{
			"svelte without a filter",
			[]sourceFile{
				{"svelte.config.js", "export default {};\n"},
				{"A.svelte", "<!-- probe -->\n<!-- svelte-ignore a11y_autofocus -->\n<input />\n"},
			},
			nil,
		},
		{
			"biome without config",
			[]sourceFile{biomeLine("// biome-ignore lint/suspicious/noDebugger: probe")},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			var got []string
			for _, hit := range NewAnalyzer().Analyze(projectContext(t, testCase.files...)) {
				got = append(got, hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
