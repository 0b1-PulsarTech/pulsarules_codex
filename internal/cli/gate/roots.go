package gate

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type repoRoots struct {
	roots   map[language.ID][]string
	flutter map[string]bool
	goWork  []string
	has     func(language.ID) bool
}

func detectRoots(repo *vcs.Repository) repoRoots {
	result, err := detect.Detect(repo.Root(), detect.Options{
		Lister: repo, MaxDepth: detect.DefaultMaxDepth,
	})
	roots, flutter := map[language.ID][]string{}, map[string]bool{}
	if err != nil {
		// Nil hides no tool, as governance does when it cannot probe.
		return repoRoots{roots: roots, flutter: flutter}
	}
	for _, lang := range []language.ID{
		language.Go, language.Dart, language.TypeScript, language.Python,
	} {
		if dirs := result.Modules.Roots(lang); len(dirs) > 0 {
			roots[lang] = dirs
		}
	}
	for _, dir := range roots[language.Dart] {
		pubspec, readErr := os.ReadFile(
			filepath.Join(repo.Root(), filepath.FromSlash(dir), "pubspec.yaml"),
		)
		if readErr == nil && strings.Contains(string(pubspec), "sdk: flutter") {
			flutter[dir] = true
		}
	}
	found := repoRoots{roots: roots, flutter: flutter, has: result.Set.Has}
	if found.goWork = workspaceUses(repo.Root()); len(found.goWork) > 0 {
		found.roots[language.Go] = workspaceRoots(found.goWork, roots[language.Go])
	}
	return found
}

func goWorkUses(root string) []string {
	//nolint:gosec // G304: root is the repository being gated.
	src, err := os.ReadFile(filepath.Join(root, "go.work"))
	if err != nil {
		return nil
	}
	uses, err := gomod.WorkUses(src)
	if err != nil {
		return nil
	}
	for idx, use := range uses {
		uses[idx] = path.Clean(filepath.ToSlash(use))
	}
	return uses
}

func workspaceUses(root string) []string {
	uses := goWorkUses(root)
	// A root module left out of the workspace would be skipped by the workspace patterns,
	// so such a repo keeps one step per module and go reports the problem.
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil && !slices.Contains(uses, ".") {
		return nil
	}
	return uses
}

func workspaceRoots(uses, detected []string) []string {
	// The detected "." stands for go.work itself unless the workspace uses it.
	others := slices.DeleteFunc(slices.Clone(detected), func(dir string) bool {
		return dir == "." || slices.Contains(uses, dir)
	})
	return slices.Sorted(slices.Values(slices.Concat(uses, others)))
}
