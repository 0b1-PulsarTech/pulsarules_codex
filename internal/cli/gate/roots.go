package gate

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func detectRoots(repo *vcs.Repository) (roots map[language.ID][]string, flutter map[string]bool) {
	result, err := detect.Detect(repo.Root(), detect.Options{
		Lister: repo, MaxDepth: detect.DefaultMaxDepth,
	})
	roots, flutter = map[language.ID][]string{}, map[string]bool{}
	if err != nil {
		return roots, flutter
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
	return roots, flutter
}
