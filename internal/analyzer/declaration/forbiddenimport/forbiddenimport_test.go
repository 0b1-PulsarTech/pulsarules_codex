package forbiddenimport

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func summaries(cache *astcache.Cache, path string, content []byte) *syntax.Cache {
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}},
			Read:    func(string) ([]byte, bool) { return content, true },
			Module:  func() string { return "" },
		},
	)
}

func analyze(
	t *testing.T, change pass.FileChange, source string, params pass.ParamSet,
) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(change.Path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	change.Extension = ".go"
	return NewAnalyzer().Analyze(&pass.Context{
		ASTCache:     cache,
		Syntax:       summaries(cache, change.Path, []byte(source)),
		ChangedFiles: []pass.FileChange{change},
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	})
}

type testCase struct {
	name     string
	change   pass.FileChange
	source   string
	params   pass.ParamSet
	wantLine int
	want     int
}

func analyzeCases() []testCase {
	const regexpSource = "package a\n\nimport (\n\t\"fmt\"\n\t\"regexp\"\n)\n\nvar _ = fmt.Sprint\n"
	regexpParams := pass.ParamSet{"imports": []any{"regexp"}}
	return []testCase{
		{"regexp flagged", pass.FileChange{Path: "a.go"}, regexpSource, regexpParams, 5, 1},
		{"idle without params", pass.FileChange{Path: "a.go"}, regexpSource, nil, 0, 0},
		{
			"other import is fine",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport \"strings\"\n\nvar _ = strings.ToLower\n", regexpParams, 0, 0,
		},
		{
			"subpackage flagged",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport \"regexp/syntax\"\n\nvar _ = syntax.Parse\n", regexpParams, 3, 1,
		},
		{
			"lookalike name is fine",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport \"regexpx\"\n\nvar _ = regexpx.Parse\n", regexpParams, 0, 0,
		},
		{
			"aliased import flagged",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport re \"regexp\"\n\nvar _ = re.MustCompile\n", regexpParams, 3, 1,
		},
		{
			"blank import flagged",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport _ \"regexp\"\n", regexpParams, 3, 1,
		},
		{
			"test file allowed by default",
			pass.FileChange{Path: "a_test.go", IsTest: true},
			regexpSource,
			regexpParams,
			0,
			0,
		},
		{
			"test support tree allowed by default",
			pass.FileChange{Path: "tests/seed/a.go"},
			regexpSource,
			regexpParams,
			0,
			0,
		},
		{
			"test file flagged when disallowed",
			pass.FileChange{Path: "a_test.go", IsTest: true},
			regexpSource,
			pass.ParamSet{"imports": []any{"regexp"}, "allow_tests": false},
			5, 1,
		},
		{
			"generated skipped",
			pass.FileChange{Path: "a.go", Generated: true},
			regexpSource,
			regexpParams,
			0,
			0,
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range analyzeCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(t, testCase.change, testCase.source, testCase.params)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
			if testCase.want == 0 {
				return
			}
			if got[0].Line != testCase.wantLine || !strings.Contains(got[0].Message, "regexp") {
				t.Fatalf("finding = %+v, want line %d naming regexp", got[0], testCase.wantLine)
			}
		})
	}
}

func TestAnalyze_NoCache(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("got %d findings, want 0", len(got))
	}
}

func TestCheckFile_Languages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		lang    language.ID
		literal string
		want    int
	}{
		{"python module", language.Python, "requests", 1},
		{"typescript single quotes", language.TypeScript, "'requests'", 1},
		{"dart double quotes", language.Dart, "\"requests\"", 1},
		{"go backquotes", language.Go, "`requests`", 1},
		{"other module", language.Python, "os", 0},
		{"python submodule of a ban", language.Python, "requests.adapters", 1},
		{"python lookalike of a ban", language.Python, "requestsx", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := &syntax.File{
				Language: testCase.lang,
				Caps:     syntax.CapImports,
				Imports:  []syntax.Import{{Literal: testCase.literal, Line: 2}},
			}
			got := NewAnalyzer().checkFile(
				pass.FileChange{Path: "mod"},
				file,
				settings{imports: []banlist.Entry{{Name: "requests"}}},
			)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestAnalyze_AllowOnly(t *testing.T) {
	t.Parallel()

	allowOnly := pass.ParamSet{"allow_only": []any{"$gostd", "acme.io/app", "gopkg.in/yaml.v3"}}
	testCases := []struct {
		name   string
		source string
		params pass.ParamSet
		want   int
	}{
		{"standard library", "package a\n\nimport \"net/http\"\n", allowOnly, 0},
		{"aliased unlisted", "package a\n\nimport t \"golang.org/x/term\"\n", allowOnly, 1},
		{"dot unlisted", "package a\n\nimport . \"golang.org/x/term\"\n", allowOnly, 1},
		{"blank unlisted", "package a\n\nimport _ \"golang.org/x/term\"\n", allowOnly, 1},
		{"listed path", "package a\n\nimport \"gopkg.in/yaml.v3\"\n", allowOnly, 0},
		{"listed subpath", "package a\n\nimport \"acme.io/app/x\"\n", allowOnly, 0},
		{"lookalike of a listed path", "package a\n\nimport \"acme.io/apps\"\n", allowOnly, 1},
		{"unlisted module", "package a\n\nimport \"golang.org/x/term\"\n", allowOnly, 1},
		{
			"standard library without the token",
			"package a\n\nimport \"fmt\"\n",
			pass.ParamSet{"allow_only": []any{"acme.io/app"}},
			1,
		},
		{
			"ban wins over the allow list",
			"package a\n\nimport \"net/http\"\n",
			pass.ParamSet{"allow_only": []any{"$gostd"}, "imports": []any{"net/http"}},
			1,
		},
		{
			"ban scoped to other files",
			"package a\n\nimport \"net/http\"\n",
			pass.ParamSet{"imports": []any{
				map[string]any{"path": "net/http", "files": []any{"**/domain/**"}},
			}},
			0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(t, pass.FileChange{Path: "a.go"}, testCase.source, testCase.params)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestIsListed_Languages(t *testing.T) {
	t.Parallel()

	allowed := []string{goStandardLibrary, "package:acme", "google"}
	testCases := []struct {
		name string
		lang language.ID
		path string
		want bool
	}{
		{"go standard library", language.Go, "os", true},
		{"token does not cover python", language.Python, "os", false},
		{"relative typescript", language.TypeScript, "./store", true},
		{"listed dart package", language.Dart, "package:acme/acme.dart", true},
		{"relative dart sibling", language.Dart, "b.dart", true},
		{"relative dart subdirectory", language.Dart, "models/c.dart", true},
		{"unlisted dart package", language.Dart, "package:other/other.dart", false},
		{"unlisted dart library", language.Dart, "dart:io", false},
		{"python submodule", language.Python, "google.cloud", true},
		{"python deep submodule", language.Python, "google.cloud.storage", true},
		{"python lookalike", language.Python, "googlex", false},
		{"python relative", language.Python, "..models", true},
		{"dot is not a separator in typescript", language.TypeScript, "google.cloud", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isListed(testCase.path, testCase.lang, allowed); got != testCase.want {
				t.Fatalf("isListed(%q) = %v, want %v", testCase.path, got, testCase.want)
			}
		})
	}
}

func TestAnalyze_PathOverride(t *testing.T) {
	t.Parallel()

	const source = "package a\n\nimport \"golang.org/x/term\"\n"
	overridden := pass.NewOverride([]string{"internal/**"}, map[string]pass.OverrideConfig{
		ID: {Params: map[string]any{"allow_only": []any{"$gostd"}}},
	})
	testCases := []struct {
		name string
		path string
		want int
	}{
		{"covered path is judged", "internal/a.go", 1},
		{"other path keeps the base params", "tools/a.go", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			cache := astcache.New()
			if _, err := cache.Parse(testCase.path, []byte(source)); err != nil {
				t.Fatal(err)
			}
			got := NewAnalyzer().Analyze(&pass.Context{
				ASTCache:     cache,
				Syntax:       summaries(cache, testCase.path, []byte(source)),
				ChangedFiles: []pass.FileChange{{Path: testCase.path, Extension: ".go"}},
				Config:       &pass.AnalysisConfig{Overrides: []pass.Override{overridden}},
			})
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestAnalyze_AllowOnlyInTests(t *testing.T) {
	t.Parallel()

	const source = "package a\n\nimport \"golang.org/x/term\"\n"
	testCases := []struct {
		name       string
		allowTests bool
		want       int
	}{
		{"test file skipped", true, 0},
		{"test file judged", false, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(
				t,
				pass.FileChange{Path: "a_test.go", IsTest: true},
				source,
				pass.ParamSet{"allow_only": []any{"$gostd"}, "allow_tests": testCase.allowTests},
			)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}
