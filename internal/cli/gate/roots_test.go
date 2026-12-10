package gate

import (
	"maps"
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestDetectRoots(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	files := map[string]string{
		"go.mod":                     "module example.test/acme\n\ngo 1.25\n",
		"app/pubspec.yaml":           "name: app\ndependencies:\n  flutter:\n    sdk: flutter\n",
		"lib/pubspec.yaml":           "name: lib\n",
		"web/tsconfig.json":          "{}\n",
		"web/main.ts":                "export const answer = 42\n",
		"tools/pyproject.toml":       "[project]\nname = \"tools\"\n",
		"tools/main.py":              "print(1)\n",
		"app/lib/main.dart":          "void main() {}\n",
		"lib/lib/lib.dart":           "int one() => 1\n",
		"unrelated/readme.txt":       "nothing\n",
		"vendor/nested/deep/go.mod":  "module example.test/deep\n",
		"vendor/nested/deep/main.go": "package main\n",
	}
	for name, body := range files {
		path := filepath.Join(fix.featDir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	vcstest.Git(t, fix.featDir, "add", ".")
	repo, err := vcs.Open(fix.featDir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	roots, flutter := detectRoots(repo)
	if got := roots[language.Go]; len(got) == 0 || got[0] != "." {
		t.Errorf("go roots = %v, want the root first", got)
	}
	for lang, want := range map[language.ID]string{
		language.TypeScript: "web", language.Python: "tools",
	} {
		if got := roots[lang]; len(got) != 1 || got[0] != want {
			t.Errorf("%s roots = %v, want [%s]", lang, got, want)
		}
	}
	if dirs := roots[language.Dart]; len(dirs) != 2 {
		t.Errorf("dart roots = %v, want app and lib", dirs)
	}
	if want := map[string]bool{"app": true}; !maps.Equal(flutter, want) {
		t.Errorf("flutter = %v, want %v", flutter, want)
	}
}
