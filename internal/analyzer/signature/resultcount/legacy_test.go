package resultcount

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func legacyCheck(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, limit int,
) []finding.Finding {
	reporter := NewAnalyzer().reporter
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		for _, site := range legacySites(node) {
			count := goast.FieldCount(site.Results)
			if count <= limit {
				continue
			}
			findings = append(findings, reporter.At(
				fc.Path,
				fset.Position(site.Pos).Line,
				fmt.Sprintf("%s returns %d results, more than the limit of %d",
					site.Name, count, limit),
				"return a named result of an anonymous struct, or a named struct type "+
					"when it is reused",
			))
		}
		return true
	})
	return findings
}

func legacySites(decl ast.Node) []goast.FuncSite {
	switch node := decl.(type) {
	case *ast.FuncDecl:
		return []goast.FuncSite{goast.FuncDeclSite(node)}
	case *ast.FuncLit:
		return []goast.FuncSite{goast.FuncLitSite(node)}
	case *ast.TypeSpec:
		funcType, ok := node.Type.(*ast.FuncType)
		if !ok {
			return nil
		}
		return []goast.FuncSite{
			{Name: node.Name.Name, Pos: node.Pos(), Results: funcType.Results},
		}
	case *ast.InterfaceType:
		return goast.InterfaceMethodSites(node)
	}
	return nil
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

func repoGoFiles(t *testing.T) map[string][]byte {
	t.Helper()

	files := map[string][]byte{}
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

func TestOracle_LegacyMatchesIR(t *testing.T) {
	t.Parallel()

	const limit = 1
	total := 0
	for path, src := range repoGoFiles(t) {
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			continue
		}
		fc := pass.FileChange{Path: path, Extension: ".go"}
		want := tuplesOf(legacyCheck(fset, fc, parsed, limit))
		cache := astcache.New()
		if _, parseErr := cache.Parse(path, src); parseErr != nil {
			t.Fatal(parseErr)
		}
		summary, ok := summaries(cache, path, src).Get(path)
		if !ok {
			t.Fatalf("no summary for %s", path)
		}
		got := tuplesOf(checkFile(fc, summary, NewAnalyzer().reporter, limit))
		if !slices.Equal(got, want) {
			t.Errorf("%s: ir = %v, legacy = %v", path, got, want)
		}
		total += len(want)
	}
	if total == 0 {
		t.Fatal("the corpus produced no findings")
	}
}
