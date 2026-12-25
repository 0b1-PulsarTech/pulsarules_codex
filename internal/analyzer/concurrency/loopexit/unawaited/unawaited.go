package unawaited

import (
	"math"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const Caps = syntax.CapCalls | syntax.CapFunctions | syntax.CapNames | syntax.CapImports

type Modules interface {
	Resolve(importer string, lang language.ID, literal string) (string, bool)
}

type Project struct {
	files   map[string]*syntax.File
	modules Modules
}

func NewProject(files map[string]*syntax.File, modules Modules) Project {
	return Project{files: files, modules: modules}
}

func (project Project) Unawaited(file *syntax.File, call syntax.Call) bool {
	if !call.IsStatement || call.Name == "" {
		return false
	}
	switch {
	case call.Package != "":
		return project.imported(file, call)
	case call.Receiver == "":
		return project.bare(file, call)
	case isSelf(file.Language, call.Receiver):
		return method(file, enclosingClass(file, call.Line), call.Name)
	}
	return false
}

func isSelf(lang language.ID, receiver string) bool {
	if lang == language.Python {
		return receiver == "self" || receiver == "cls"
	}
	return receiver == "this"
}

func (project Project) bare(file *syntax.File, call syntax.Call) bool {
	// A Dart class member is in scope without this, and shadows every top-level name.
	if class := enclosingClass(file, call.Line); class != "" && file.Language == language.Dart {
		if declaresMethod(file, class, call.Name) {
			return !rebound(file, call.Name) && method(file, class, call.Name)
		}
		if !closedClass(file, class) {
			return false
		}
	}
	if isBound(file, call.Name, false) {
		return false
	}
	switch declarations(file, call.Name) {
	case 0:
		return file.Language == language.Dart && project.dartImport(file, call.Name)
	case 1:
		return onlyAsync(topLevel(file, call.Name))
	}
	return false
}

func enclosingClass(file *syntax.File, line int) string {
	class, size := "", math.MaxInt
	for _, fn := range file.Functions {
		span := fn.Span()
		// An inner function on the same lines comes later, so it wins the tie.
		if (fn.Class != "" || fn.BindsThis) && line >= span.Line && line <= span.EndLine &&
			span.EndLine-span.Line <= size {
			class, size = fn.Class, span.EndLine-span.Line
		}
	}
	return class
}

func closedClass(file *syntax.File, class string) bool {
	return slices.ContainsFunc(file.Classes, func(item syntax.Class) bool {
		return item.Name == class && !item.Inherits
	})
}

func declaresMethod(file *syntax.File, class, name string) bool {
	return slices.ContainsFunc(file.Functions, func(fn syntax.Function) bool {
		return fn.Class == class && fn.Name == name
	})
}

func method(file *syntax.File, class, name string) bool {
	isField := func(item syntax.Name) bool {
		return item.Kind == syntax.NameField && item.Name == name
	}
	if class == "" || isBound(file, name, true) || slices.ContainsFunc(file.Names, isField) {
		return false
	}
	var found []syntax.Function
	for _, fn := range file.Functions {
		if fn.Class == class && fn.Name == name {
			found = append(found, fn)
		}
	}
	return onlyAsync(found)
}

func onlyAsync(found []syntax.Function) bool { return len(found) == 1 && found[0].Async }

func topLevel(file *syntax.File, name string) []syntax.Function {
	var found []syntax.Function
	for _, fn := range file.Functions {
		if fn.TopLevel && fn.Name == name {
			found = append(found, fn)
		}
	}
	return found
}

func rebound(file *syntax.File, name string) bool {
	return isBound(file, name, false) || declarations(file, name) != 0
}

func isBound(file *syntax.File, name string, member bool) bool {
	return slices.Contains(file.Bindings, syntax.Binding{Name: name, Member: member})
}

func declarations(file *syntax.File, name string) int {
	count := 0
	for _, item := range file.Names {
		if item.Name == name && item.Kind != syntax.NameMethod &&
			item.Kind != syntax.NameImportAlias {
			count++
		}
	}
	return count
}
