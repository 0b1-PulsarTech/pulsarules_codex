package validate

import (
	"context"
	"fmt"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func isStdlibImport(path string) bool {
	first, _, _ := strings.Cut(path, "/")
	return !strings.Contains(first, ".")
}

func stdlibOnlyFile(file *ast.File) bool {
	return !slices.ContainsFunc(file.Imports, func(spec *ast.ImportSpec) bool {
		return !isStdlibImport(strings.Trim(spec.Path.Value, `"`))
	})
}

func TestMain(m *testing.M) {
	if build.Default.GOROOT == "" {
		out, err := exec.CommandContext(context.Background(), "go", "env", "GOROOT").Output()
		if err != nil {
			fmt.Fprintf(os.Stderr, "go env GOROOT: %v\n", err)
			os.Exit(1)
		}
		build.Default.GOROOT = strings.TrimSpace(string(out))
	}
	os.Exit(m.Run())
}

func typeCheckExample(src string) error {
	// A leading comment marks an excerpt with elided imports; only bare files are checked.
	if !strings.HasPrefix(strings.TrimSpace(src), "package ") {
		return nil
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "example.go", src, parser.SkipObjectResolution)
	if err != nil || !stdlibOnlyFile(file) {
		return err
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	_, err = conf.Check(file.Name.Name, fset, []*ast.File{file}, nil)
	return err
}

func TestTypeCheckExample(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		src     string
		wantErr bool
	}{
		{"valid", "package p\n\nimport \"errors\"\n\nvar Err = errors.New(\"x\")", false},
		{"fragment is skipped", "x := 1", false},
		{"labelled excerpt is skipped", "// c\npackage p\n\nvar _ = missing", false},
		{
			"third party import is skipped",
			"package p\n\nimport \"example.test/x\"\n\nvar _ = x.Y",
			false,
		},
		{"undefined name", "package p\n\nvar _ = missing", true},
		{"unused import", "package p\n\nimport \"errors\"", true},
		{"syntax error", "package p\n\nfunc F() {", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			err := typeCheckExample(testCase.src)
			if (err != nil) != testCase.wantErr {
				t.Errorf("err = %v, wantErr = %v", err, testCase.wantErr)
			}
		})
	}
}

func TestExamplesTypeCheck(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	check := func(kind knowledge.Kind, id string) {
		for _, fence := range goFences(idx.Body(kind, id)) {
			if checkErr := typeCheckExample(fence.Text); checkErr != nil {
				t.Errorf("%s %s go example at line %d: %v", kind, id, fence.Line, checkErr)
			}
		}
	}
	for _, pattern := range idx.Patterns {
		check(knowledge.KindPattern, pattern.ID)
	}
	for _, rule := range idx.Rules {
		if slices.Contains(rule.Tags, "go") {
			check(knowledge.KindRule, rule.ID)
		}
	}
}
