package forbiddenimport

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func legacyCheckFile(
	fset *token.FileSet, path string, file *ast.File, forbidden []string,
) []string {
	var tuples []string
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !slices.Contains(forbidden, got) {
			continue
		}
		tuples = append(tuples, fmt.Sprintf("%s|%d|import %q is forbidden in this project",
			path, fset.Position(spec.Pos()).Line, got))
	}
	return tuples
}

func tuplesOf(found []finding.Finding) []string {
	tuples := make([]string, 0, len(found))
	for _, item := range found {
		tuples = append(tuples, fmt.Sprintf("%s|%d|%s", item.File, item.Line, item.Message))
	}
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

	forbidden := []string{"fmt", "strings", "go/ast", "regexp"}
	params := pass.ParamSet{
		"imports":             []any{"fmt", "strings", "go/ast", "regexp"},
		pass.ParamTestSupport: []any{"**/no_such_support_tree/**"},
	}
	total := 0
	for path, src := range repoGoFiles(t) {
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			continue
		}
		want := legacyCheckFile(fset, path, parsed, forbidden)
		cache := astcache.New()
		if _, parseErr := cache.Parse(path, src); parseErr != nil {
			t.Fatal(parseErr)
		}
		got := tuplesOf(NewAnalyzer().Analyze(&pass.Context{
			ASTCache:     cache,
			Syntax:       summaries(cache, path, src),
			ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
			Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				ID: {Enabled: true, Params: params},
			}},
		}))
		if !slices.Equal(got, want) {
			t.Errorf("%s: ir = %v, legacy = %v", path, got, want)
		}
		total += len(want)
	}
	if total == 0 {
		t.Fatal("the corpus produced no findings")
	}
}
