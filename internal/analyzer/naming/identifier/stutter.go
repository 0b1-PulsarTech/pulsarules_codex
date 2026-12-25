package identifier

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/rolesuffix"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func checkStutter(file *syntax.File, bound syntax.Name) (violation, bool) {
	if bound.Kind != syntax.NameType || !bound.Exported || bound.Local {
		return violation{}, false
	}
	if rolesuffix.Qualifies(bound.Name, rolesuffix.Default()) {
		return violation{}, false
	}
	pkg := packageName(file)
	want := strings.ToLower(strings.ReplaceAll(pkg, "_", ""))
	words := identwords.Split(bound.Name)
	// The last word is left out: a type named exactly after its package is right.
	for count := 1; count < len(words); count++ {
		if strings.ToLower(strings.Join(words[:count], "")) == want {
			msg := fmt.Sprintf("type %q repeats the package name %q", bound.Name, pkg)
			return violation{message: msg, remedy: "drop the repeated words"}, true
		}
	}
	return violation{}, false
}

func packageName(file *syntax.File) string {
	switch file.Language {
	case language.Go:
		if file.Package != "main" {
			return file.Package
		}
	case language.Python:
		return pythonModule(file.Path)
	}
	return ""
}

func pythonModule(file string) string {
	base := path.Base(filepath.ToSlash(file))
	stem := strings.TrimSuffix(base, path.Ext(base))
	if stem == "__init__" || stem == "__main__" || isTestModule(stem) {
		return ""
	}
	return stem
}

func isTestModule(stem string) bool {
	trimmed := stem
	if rest, found := strings.CutPrefix(trimmed, "test_"); found {
		trimmed = rest
	}
	if rest, found := strings.CutSuffix(trimmed, "_test"); found {
		trimmed = rest
	}
	return trimmed != stem
}
