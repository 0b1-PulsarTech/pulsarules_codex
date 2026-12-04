package variadicindex

import (
	"fmt"
	"go/ast"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func legacyCheck(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	report := func(index *ast.IndexExpr, name string) {
		findings = append(findings, reporter.At(
			fc.Path,
			fset.Position(index.Pos()).Line,
			fmt.Sprintf("variadic parameter %s is read by position", name),
			"take a named options struct, or range over the values instead of indexing them",
		))
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.FuncDecl:
			legacyScanFunc(typed.Type, typed.Body, report)
		case *ast.FuncLit:
			legacyScanFunc(typed.Type, typed.Body, report)
		}
		return true
	})
	return findings
}

func legacyScanFunc(fn *ast.FuncType, body *ast.BlockStmt, report func(*ast.IndexExpr, string)) {
	name := legacyVariadicName(fn)
	if name == "" || body == nil {
		return
	}
	walker := legacyScope{name: name, report: report}
	walker.topStmts(body.List)
}

func legacyVariadicName(fn *ast.FuncType) string {
	params := fn.Params.List
	if len(params) == 0 {
		return ""
	}
	last := params[len(params)-1]
	if _, ok := last.Type.(*ast.Ellipsis); !ok || len(last.Names) == 0 {
		return ""
	}
	return last.Names[len(last.Names)-1].Name
}

func tuplesOf(found []finding.Finding) []string {
	tuples := make([]string, 0, len(found))
	for _, item := range found {
		tuples = append(tuples, fmt.Sprintf("%s|%d|%s|%s|%s",
			item.File, item.Line, item.Severity, item.Message, item.Suggestion))
	}
	slices.Sort(tuples)
	return tuples
}

func oracleCorpus(t *testing.T) map[string][]byte {
	t.Helper()

	files := map[string][]byte{
		"top.go": []byte("package p\n\nvar top = func(opts ...int) int {\n\treturn opts[0]\n}\n"),
		"nest.go": []byte(
			"package p\n\nfunc run(opts ...int) int {\n\tfn := func(opts ...int) int {\n" +
				"\t\treturn opts[1]\n\t}\n\tif true {\n\t\topts := []int{1}\n\t\t_ = opts[0]\n\t}\n" +
				"\treturn fn(opts...) + opts[2]\n}\n",
		),
	}
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skipped := []string{".git", "testdata", "generated"}
		if entry.IsDir() && slices.Contains(skipped, entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		src, readErr := os.ReadFile(path)
		files[path] = src
		return readErr
	}
	if err := filepath.WalkDir("../../../..", walk); err != nil || len(files) < 500 {
		t.Fatalf("read %d files, err %v", len(files), err)
	}
	return files
}
