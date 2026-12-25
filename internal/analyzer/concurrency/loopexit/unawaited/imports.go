package unawaited

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (project Project) imported(file *syntax.File, call syntax.Call) bool {
	module, name := call.Package, call.Name
	if head, tail, isDotted := strings.Cut(name, "."); isDotted {
		// Only Python imports a module by name from its package and calls through it.
		if file.Language != language.Python || call.Receiver != call.Local {
			return false
		}
		module, name = strings.TrimSuffix(module, ".")+"."+head, tail
	}
	local := call.Local
	if local == "" {
		local = name
	}
	if rebound(file, local) {
		return false
	}
	if file.Language == language.Dart {
		return project.dartPrefixed(file, local, name)
	}
	target, isFound := project.target(file, module)
	return isFound && !isBound(target, name, false) &&
		declarations(target, name) == 1 && onlyAsync(topLevel(target, name))
}

func (project Project) dartImport(file *syntax.File, name string) bool {
	if strings.HasPrefix(name, "_") {
		return false
	}
	var found []syntax.Function
	for _, imported := range file.Imports {
		if !offers(imported, "", name) {
			continue
		}
		if target, isFound := project.target(file, imported.Literal); isFound {
			found = append(found, topLevel(target, name)...)
		}
	}
	return onlyAsync(found)
}

func (project Project) dartPrefixed(file *syntax.File, prefix, name string) bool {
	var shared []syntax.Import
	for _, imported := range file.Imports {
		if imported.Prefix == prefix {
			shared = append(shared, imported)
		}
	}
	if len(shared) != 1 || !offers(shared[0], prefix, name) {
		return false
	}
	target, isFound := project.target(file, shared[0].Literal)
	return isFound && declarations(target, name) == 1 && onlyAsync(topLevel(target, name))
}

func offers(imported syntax.Import, prefix, name string) bool {
	if imported.Prefix != prefix || slices.Contains(strings.Fields(imported.Hide), name) {
		return false
	}
	return imported.Show == "" || slices.Contains(strings.Fields(imported.Show), name)
}

func (project Project) target(file *syntax.File, module string) (*syntax.File, bool) {
	path, isResolved := project.modules.Resolve(file.Path, file.Language, module)
	if !isResolved {
		return nil, false
	}
	target, isFound := project.files[path]
	return target, isFound
}
