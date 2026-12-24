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
		{"other language", language.TypeScript, "eslint-disable a", "", nil},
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
			got := rulesTurnedOff(files, dir, language.Python, "pkg/a.py")
			if got.path != testCase.want {
				t.Errorf("path = %q, want %q", got.path, testCase.want)
			}
		})
	}
}
