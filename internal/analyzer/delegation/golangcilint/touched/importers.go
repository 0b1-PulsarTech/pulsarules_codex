package touched

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func (found *survey) importers() []string {
	quoted := map[string]bool{}
	for dir := range found.altered {
		if importPath := found.importPath(dir); importPath != "" {
			quoted[strconv.Quote(importPath)] = true
		}
	}
	if len(quoted) == 0 || found.ctx.Workspace == nil {
		return nil
	}
	dirs, tagged, outside := nameSet{}, nameSet{}, nameSet{}
	found.ctx.Workspace.Walk(func(name, ext string) bool {
		dir := path.Dir(name)
		if ext != ".go" || gomod.IsHiddenName(path.Base(name)) || !gomod.IsPackageDir(dir) ||
			!found.imports(name, quoted) {
			return true
		}
		switch {
		case found.ctx.Modules.Excludes(name):
			outside.add(dir)
		case !found.builds(name):
			tagged.add(name)
		default:
			dirs.add(dir)
		}
		return true
	})
	found.gap("packages outside --module that import a changed one", outside)
	found.gap("files the build tags leave out that import a changed package", tagged)
	return dirs.sorted()
}

func (found *survey) imports(name string, quoted map[string]bool) bool {
	// Read past the shared cache, which would keep every Go file of the workspace in memory.
	src, err := os.ReadFile(found.abs(name))
	if err != nil || !mentions(src, quoted) {
		return false
	}
	parsed, _ := parser.ParseFile(token.NewFileSet(), name, src, parser.ImportsOnly)
	if parsed == nil {
		return false
	}
	for _, spec := range parsed.Imports {
		if quoted[spec.Path.Value] {
			return true
		}
	}
	return false
}

func mentions(src []byte, quoted map[string]bool) bool {
	for text := range quoted {
		if bytes.Contains(src, []byte(text)) {
			return true
		}
	}
	return false
}
