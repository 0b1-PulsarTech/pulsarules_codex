package vcstest

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type listedPackage struct {
	ImportPath string
	Dir        string
	Deps       []string
}

func TestEveryGitReachingPackageScrubsInTestMain(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "..")
	cmd := exec.CommandContext(
		t.Context(), "go", "list", "-deps", "-test", "-json=ImportPath,Dir,Deps", "./...",
	)
	cmd.Dir = root
	cmd.Env = Env()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go list: %v\n%s", err, stderr.String())
	}

	decoder := json.NewDecoder(&stdout)
	var offenders []string
	for decoder.More() {
		var pkg listedPackage
		if err := decoder.Decode(&pkg); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if reachesGit(pkg) && !scrubsInTestMain(t, pkg.Dir) {
			offenders = append(offenders, pkg.ImportPath)
		}
	}
	if len(offenders) > 0 {
		t.Errorf("no TestMain calls vcstest.Scrub() in:\n%s", strings.Join(offenders, "\n"))
	}
}

func reachesGit(pkg listedPackage) bool {
	if !strings.HasSuffix(pkg.ImportPath, ".test") || strings.Contains(pkg.ImportPath, "/vcstest") {
		return false
	}
	return slices.ContainsFunc(pkg.Deps, func(dep string) bool {
		return strings.HasSuffix(dep, "/internal/vcs") ||
			strings.HasSuffix(dep, "/internal/process") ||
			strings.HasSuffix(dep, "/internal/vcs/vcstest")
	})
}

func scrubsInTestMain(t *testing.T, dir string) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*_test.go"))
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	for _, path := range files {
		file, parseErr := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if parseErr != nil {
			t.Fatalf("parse %s: %v", path, parseErr)
		}
		if fileScrubsInTestMain(file) {
			return true
		}
	}
	return false
}

func fileScrubsInTestMain(file *ast.File) bool {
	names := importNames(file, vcstestImport)
	scrubs := false
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "TestMain" || fn.Recv != nil || fn.Body == nil {
			continue
		}
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, isCall := node.(*ast.CallExpr)
			if isCall && isSelectorOf(call.Fun, names) && selectorName(call.Fun) == "Scrub" {
				scrubs = true
			}
			return true
		})
	}
	return scrubs
}

func selectorName(expr ast.Expr) string {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return ""
	}
	return sel.Sel.Name
}
