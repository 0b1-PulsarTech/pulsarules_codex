package siblingreplace

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type module struct {
	dir        string
	path       string
	line       int
	replaced   map[string]bool
	imports    map[string]bool
	libImports map[string]bool
}

func (mod module) goModPath() string {
	return path.Join(mod.dir, "go.mod")
}

func unparsable(reporter finding.Reporter, file string, err error) finding.Finding {
	hit := reporter.At(file, 0, file+" cannot be parsed", err.Error())
	hit.Severity = finding.SeverityWarning
	hit.Category = finding.CatProject
	return hit
}

func loadModules(ctx *pass.Context, reporter finding.Reporter) ([]*module, []finding.Finding) {
	src, ok := ctx.Sources.Read("go.work")
	if !ok {
		return nil, nil
	}
	uses, err := gomod.WorkUses(src)
	if err != nil {
		return nil, []finding.Finding{unparsable(reporter, "go.work", err)}
	}
	var modules []*module
	var findings []finding.Finding
	for _, use := range uses {
		dir := path.Clean(strings.ReplaceAll(use, "\\", "/"))
		// A member outside the project root cannot be read through the provider.
		if dir == ".." || strings.HasPrefix(dir, "../") || path.IsAbs(dir) {
			continue
		}
		mod, modErr := readModule(ctx, dir)
		if modErr != nil {
			findings = append(findings, unparsable(reporter, path.Join(dir, "go.mod"), modErr))
		}
		if mod != nil {
			modules = append(modules, mod)
		}
	}
	fsys := os.DirFS(ctx.ProjectDir)
	for _, mod := range modules {
		collectImports(fsys, mod)
	}
	return modules, findings
}

func readModule(ctx *pass.Context, dir string) (*module, error) {
	src, ok := ctx.Sources.Read(path.Join(dir, "go.mod"))
	if !ok {
		return nil, nil
	}
	file, err := modfile.Parse("go.mod", src, nil)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", dir, err)
	}
	if file.Module == nil {
		return nil, nil
	}
	mod := &module{
		dir: dir, path: file.Module.Mod.Path, line: file.Module.Syntax.Start.Line,
		replaced: make(map[string]bool), imports: make(map[string]bool),
		libImports: make(map[string]bool),
	}
	for _, replace := range file.Replace {
		mod.replaced[replace.Old.Path] = true
	}
	return mod, nil
}

func collectImports(fsys fs.FS, mod *module) {
	fset := token.NewFileSet()
	// The shared skip set hides build/ and generated/, which can hold real members, so only
	// what go itself ignores is pruned: vendor, testdata, dot directories, nested modules.
	_ = fs.WalkDir(fsys, mod.dir, func(file string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fs.SkipDir
		}
		if entry.IsDir() {
			return pruneDir(fsys, mod.dir, file, entry.Name())
		}
		isTest := strings.HasSuffix(file, "_test.go")
		for _, imp := range fileImports(fsys, fset, file) {
			mod.imports[imp] = true
			if !isTest {
				mod.libImports[imp] = true
			}
		}
		return nil
	})
}

func fileImports(fsys fs.FS, fset *token.FileSet, file string) []string {
	if path.Ext(file) != ".go" {
		return nil
	}
	src, err := fs.ReadFile(fsys, file)
	if err != nil {
		return nil
	}
	parsed, err := parser.ParseFile(fset, file, src, parser.ImportsOnly)
	if err != nil {
		return nil
	}
	var imports []string
	for _, spec := range parsed.Imports {
		if imp, unquoteErr := strconv.Unquote(spec.Path.Value); unquoteErr == nil {
			imports = append(imports, imp)
		}
	}
	return imports
}

func pruneDir(fsys fs.FS, root, dir, name string) error {
	if dir == root {
		return nil
	}
	if name == "vendor" || name == "testdata" || strings.HasPrefix(name, ".") {
		return fs.SkipDir
	}
	if _, err := fs.Stat(fsys, path.Join(dir, "go.mod")); err == nil {
		return fs.SkipDir
	}
	return nil
}
