package unusedexport

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/wordscan"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const importPrefix = "import "

func moduleKey(file string, lang language.ID) string {
	if lang != language.Python {
		return ""
	}
	slashed := filepath.ToSlash(file)
	stem := strings.TrimSuffix(path.Base(slashed), path.Ext(slashed))
	if stem == "__init__" {
		stem = path.Base(path.Dir(slashed))
	}
	return importPrefix + stem
}

func loaderNames() []string {
	return []string{
		"import_module", "spec_from_file_location", "SourceFileLoader",
		"iter_modules", "walk_packages", "run_path", "__import__",
	}
}

func (counts mentions) loadsByPath(module string) bool {
	if module == "" || counts[module] > 0 {
		return false
	}
	return slices.ContainsFunc(loaderNames(), func(name string) bool { return counts[name] > 0 })
}

func importedNames(text string) []string {
	var names []string
	isOpen := false
	for line := range strings.Lines(text) {
		trimmed := strings.TrimSpace(line)
		isImport := strings.HasPrefix(trimmed, importPrefix) || strings.HasPrefix(trimmed, "from ")
		if !isImport && !isOpen {
			continue
		}
		names = append(names, wordscan.Words(trimmed)...)
		isOpen = !strings.Contains(trimmed, ")") && (isOpen || strings.Contains(trimmed, "("))
	}
	return names
}
