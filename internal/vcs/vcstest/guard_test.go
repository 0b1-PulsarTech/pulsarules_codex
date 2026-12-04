package vcstest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const vcstestImport = "github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"

func TestNoTestSpawnsGitDirectly(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..")
	var offenders []string

	walkErr := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return err
		}
		if strings.Contains(filepath.ToSlash(path), "/vcs/vcstest/") {
			return nil
		}
		offenders = append(offenders, directGitCallsInFile(t, path)...)
		return nil
	})

	if walkErr != nil {
		t.Fatalf("walk: %v", walkErr)
	}
	if len(offenders) > 0 {
		t.Errorf(
			"tests must run git through vcstest, not os/exec:\n%s",
			strings.Join(offenders, "\n"),
		)
	}
}

func directGitCallsInFile(t *testing.T, path string) []string {
	t.Helper()
	if isKnownRunner(filepath.ToSlash(path)) {
		return nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return directGitCalls(fset, file)
}

func isKnownRunner(path string) bool {
	for _, suffix := range []string{
		"internal/analyzer/syntax/dartsyntax/embed_test.go",
		"internal/host/codex/hooks_test.go",
	} {
		if strings.HasSuffix(path, suffix) {
			return true
		}
	}
	return false
}

func directGitCalls(fset *token.FileSet, file *ast.File) []string {
	names := importNames(file, "os/exec")
	var found []string
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if ok && isCommandCall(call, names) && !firstArgIsSafe(call, file) {
			found = append(found, fset.Position(call.Pos()).String())
		}
		return true
	})
	return found
}

func importNames(file *ast.File, path string) map[string]bool {
	names := map[string]bool{}
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil || got != path {
			continue
		}
		name := filepath.Base(path)
		if spec.Name != nil {
			name = spec.Name.Name
		}
		names[name] = true
	}
	return names
}

func isCommandCall(call *ast.CallExpr, names map[string]bool) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !strings.HasPrefix(sel.Sel.Name, "Command") {
		return false
	}
	pkg, isIdent := sel.X.(*ast.Ident)
	return isIdent && names[pkg.Name]
}

func firstArgIsSafe(call *ast.CallExpr, file *ast.File) bool {
	idx := 0
	if strings.HasSuffix(selectorName(call.Fun), "Context") {
		idx = 1
	}
	if len(call.Args) <= idx {
		return true
	}
	switch arg := call.Args[idx].(type) {
	case *ast.BasicLit:
		return arg.Value != `"git"`
	case *ast.CallExpr:
		return isSelectorOf(arg.Fun, importNames(file, vcstestImport))
	case *ast.IndexExpr:
		return isSelectorOf(arg.X, map[string]bool{"os": true})
	}
	return false
}

func isSelectorOf(expr ast.Expr, names map[string]bool) bool {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, isIdent := sel.X.(*ast.Ident)
	return isIdent && names[pkg.Name]
}
