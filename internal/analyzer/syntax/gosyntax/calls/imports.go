package calls

import (
	"go/ast"
	"path"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func importPaths(file *ast.File) (named map[string]string, dotted []string) {
	named = make(map[string]string, len(file.Imports))
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil {
			continue
		}
		switch {
		case spec.Name == nil:
			named[path.Base(got)], named[packageName(got)] = got, got
		case spec.Name.Name == ".":
			dotted = append(dotted, got)
		case spec.Name.Name != "_":
			named[spec.Name.Name] = got
		}
	}
	return named, dotted
}

func packageName(importPath string) string {
	base := path.Base(importPath)
	// The major version is the last element of a path and is not in the package name.
	if digits, isVersion := strings.CutPrefix(base, "v"); isVersion && path.Dir(importPath) != "." {
		if _, err := strconv.Atoi(digits); err == nil {
			base = path.Base(path.Dir(importPath))
		}
	}
	base, _, _ = strings.Cut(strings.TrimPrefix(base, "go-"), ".")
	return base
}

func NewCallee(file *ast.File) func(*ast.CallExpr) syntax.Call {
	run := &scan{}
	run.imports, run.dots = importPaths(file)
	return run.callee
}

func (run *scan) callee(call *ast.CallExpr) (built syntax.Call) {
	switch fun := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		built.Name = fun.Name
	case *ast.SelectorExpr:
		built.Name = fun.Sel.Name
		built.Receiver = receiverText(fun.X)
		built.Package = run.packageOf(fun.X)
		if built.Receiver == "" {
			built.Via = pathOf(fun)
		}
	}
	return built
}

func (run *scan) importRefs(file *ast.File) {
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil || (spec.Name != nil && spec.Name.Name == "_") {
			continue
		}
		run.facts.Refs = append(
			run.facts.Refs,
			syntax.Ref{Line: run.line(spec.Pos()), Package: got},
		)
	}
}
