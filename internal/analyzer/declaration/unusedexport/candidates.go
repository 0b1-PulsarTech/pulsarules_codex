package unusedexport

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type candidate struct {
	file string
	name syntax.Name
}

func candidatesIn(fc pass.FileChange, file *syntax.File, cfg settings) []candidate {
	if excludedFile(fc, cfg) {
		return nil
	}
	var found []candidate
	for _, name := range file.Names {
		if !candidateName(name, cfg) {
			continue
		}
		if name.Kind == syntax.NameFunction && !topLevelFunction(file, name) {
			continue
		}
		found = append(found, candidate{file: fc.Path, name: name})
	}
	return found
}

func excludedFile(fc pass.FileChange, cfg settings) bool {
	if fc.Generated || strings.HasSuffix(fc.Path, ".d.ts") {
		return true
	}
	if fc.WithTestSupport(cfg.testSupport).IsTest || cfg.public.Match(fc.Path) {
		return true
	}
	return false
}

func candidateName(name syntax.Name, cfg settings) bool {
	if !name.Exported || name.Implicit || name.Dictated || name.Exempt {
		return false
	}
	if name.Kind != syntax.NameType && name.Kind != syntax.NameFunction {
		return false
	}
	if name.Kind == syntax.NameType && name.Local {
		return false
	}
	if name.Name == "main" || name.Name == "init" || slices.Contains(cfg.allow, name.Name) {
		return false
	}
	return true
}

func topLevelFunction(file *syntax.File, name syntax.Name) bool {
	for _, function := range file.Functions {
		if function.Name != name.Name || function.Line != name.Line {
			continue
		}
		if function.Kind != syntax.FuncFunction {
			continue
		}
		if function.TopLevel || file.Language == language.Go {
			return true
		}
	}
	return false
}
