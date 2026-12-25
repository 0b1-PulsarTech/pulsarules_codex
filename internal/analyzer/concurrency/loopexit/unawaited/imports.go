package unawaited

import (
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
		if target, isFound := project.target(file, imported.Literal); isFound {
			found = append(found, topLevel(target, name)...)
		}
	}
	return onlyAsync(found)
}

func (project Project) target(file *syntax.File, module string) (*syntax.File, bool) {
	path, isResolved := project.modules.Resolve(file.Path, file.Language, module)
	if !isResolved {
		return nil, false
	}
	target, isFound := project.files[path]
	return target, isFound
}
