package detect

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestModules_Roots(t *testing.T) {
	t.Parallel()

	files := []string{
		"go.work",
		"apps/b/go.mod",
		"apps/a/go.mod",
		"web/pubspec.yaml",
		"web/lib/a.dart",
	}
	mods := classify(files, 3, 0).Modules
	if got, want := mods.Roots(
		language.Go,
	), []string{
		".",
		"apps/a",
		"apps/b",
	}; !slices.Equal(
		got,
		want,
	) {
		t.Errorf("go roots = %v, want %v", got, want)
	}
	if got, want := mods.Roots(language.Dart), []string{"web"}; !slices.Equal(got, want) {
		t.Errorf("dart roots = %v, want %v", got, want)
	}
	if got := mods.Roots(language.Rust); len(got) != 0 {
		t.Errorf("rust roots = %v, want none", got)
	}
}

func TestModules_Nearest(t *testing.T) {
	t.Parallel()

	files := []string{"go.work", "apps/a/go.mod", "apps/ab/go.mod", "apps/a/b/go.mod"}
	mods := classify(files, 3, 0).Modules

	testCases := []struct {
		name     string
		lang     Language
		path     string
		wantRoot string
		wantOK   bool
	}{
		{
			name:     "inner module wins",
			lang:     language.Go,
			path:     "apps/a/x/main.go",
			wantRoot: "apps/a",
			wantOK:   true,
		},
		{
			name:     "sibling prefix is not a parent",
			lang:     language.Go,
			path:     "apps/abc/main.go",
			wantRoot: ".",
			wantOK:   true,
		},
		{
			name:     "root catches the rest",
			lang:     language.Go,
			path:     "tools/main.go",
			wantRoot: ".",
			wantOK:   true,
		},
		{
			name:     "directory equal to a root",
			lang:     language.Go,
			path:     "apps/a",
			wantRoot: "apps/a",
			wantOK:   true,
		},
		{
			name:     "directory equal to a nested root",
			lang:     language.Go,
			path:     "apps/a/b",
			wantRoot: "apps/a/b",
			wantOK:   true,
		},
		{
			name:     "dot slash path",
			lang:     language.Go,
			path:     "./apps/a/x/main.go",
			wantRoot: "apps/a",
			wantOK:   true,
		},
		{
			name:     "other language has no module",
			lang:     language.Dart,
			path:     "apps/a/x.dart",
			wantRoot: "",
			wantOK:   false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root, ok := mods.Nearest(testCase.lang, testCase.path)
			if root != testCase.wantRoot || ok != testCase.wantOK {
				t.Errorf("Nearest(%v, %q) = (%q, %v), want (%q, %v)",
					testCase.lang, testCase.path, root, ok, testCase.wantRoot, testCase.wantOK)
			}
		})
	}
}

func TestManifests(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		lang language.ID
		want []string
	}{
		{language.Go, []string{"go.mod", "go.work"}},
		{language.Dart, []string{"pubspec.yaml"}},
		{language.Python, []string{"pyproject.toml"}},
		{language.Svelte, []string{"svelte.config.js", "svelte.config.ts", "package.json"}},
		{language.Proto, nil},
	}
	for _, testCase := range testCases {
		t.Run(string(testCase.lang), func(t *testing.T) {
			t.Parallel()

			if got := Manifests(testCase.lang); !slices.Equal(got, testCase.want) {
				t.Fatalf("Manifests(%s) = %v, want %v", testCase.lang, got, testCase.want)
			}
		})
	}
}
