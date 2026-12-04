package bodyheader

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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast/testfunc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func legacyCheck(
	fset *token.FileSet,
	fc pass.FileChange,
	file *ast.File,
	reporter finding.Reporter,
	minLines int,
) []finding.Finding {
	var findings []finding.Finding
	for _, site := range legacySites(fc, file) {
		groups := legacyHeaderGroups(file.Comments, site.Body)
		lines := 0
		for _, group := range groups {
			lines += goast.ProseLines(group)
		}
		if lines < minLines {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			fset.Position(groups[0].Pos()).Line,
			fmt.Sprintf("%s opens with a %d-line comment block", site.Name, lines),
			"delete it; a removed doc comment is never moved into the body, "+
				"keep only a one-line why at the statement it explains",
		))
	}
	return findings
}

func legacySites(fc pass.FileChange, file *ast.File) []goast.FuncSite {
	var sites []goast.FuncSite
	ast.Inspect(file, func(node ast.Node) bool {
		switch fn := node.(type) {
		case *ast.FuncDecl:
			if testfunc.Covers(fc, file, fn) {
				return false
			}
			if fn.Body != nil {
				sites = append(sites, goast.FuncDeclSite(fn))
			}
		case *ast.FuncLit:
			sites = append(sites, goast.FuncLitSite(fn))
		}
		return true
	})
	return sites
}

func legacyHeaderGroups(all []*ast.CommentGroup, body *ast.BlockStmt) []*ast.CommentGroup {
	limit := body.Rbrace
	if len(body.List) > 0 {
		limit = body.List[0].Pos()
	}
	var groups []*ast.CommentGroup
	for _, group := range all {
		if group.Pos() > body.Lbrace && group.End() <= limit &&
			!goast.IsDirectiveGroup(group) && !goast.IsSimplificationGroup(group) {
			groups = append(groups, group)
		}
	}
	return groups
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
		"edge.go": []byte("package p\n\nfunc a() { // one\n\t// two\n\t_ = 1\n}\n\n" +
			"func b() {\n\t/* x\n\ty */\n}\n\nvar c = func() {\n\t// p\n\n\t// q\n\t_ = 1\n}\n\n" +
			"func d() {\n\t//nolint:x // y\n\t// z\n\t// w\n\t_ = 1\n}\n\nfunc e() {\n\t_ = 1\n}\n"),
		"edge_test.go": []byte("package p\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {\n" +
			"\t// a\n\t// b\n\tf := func() {\n\t\t// c\n\t\t// d\n\t}\n\t_ = f\n}\n\n" +
			"var g = func() {\n\t// a\n\t// b\n}\n\nfunc plain() {\n\t// a\n\t// b\n}\n"),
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

func TestOracle_LegacyMatchesIR(t *testing.T) {
	t.Parallel()

	total := 0
	for path, src := range oracleCorpus(t) {
		fset := token.NewFileSet()
		parsed, err := parser.ParseFile(fset, path, src, parser.ParseComments)
		if err != nil {
			continue
		}
		minLines := 2
		if !strings.Contains(path, "/") {
			minLines = 1
		}
		fc := pass.FileChange{
			Path:      path,
			Extension: ".go",
			IsTest:    strings.HasSuffix(path, "_test.go"),
		}
		reporter := NewAnalyzer().reporter
		want := tuplesOf(legacyCheck(fset, fc, parsed, reporter, minLines))
		got := tuplesOf(checkFile(fc, summarize(t, path, string(src)), reporter, minLines))
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n ir     = %v\n legacy = %v", path, got, want)
		}
		total += len(want)
	}
	if total == 0 {
		t.Fatal("the corpus produced no findings")
	}
}
