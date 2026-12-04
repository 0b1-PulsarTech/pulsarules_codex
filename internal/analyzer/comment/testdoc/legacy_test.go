package testdoc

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

type legacyScan struct {
	fset     *token.FileSet
	fc       pass.FileChange
	file     *ast.File
	reporter finding.Reporter
}

func legacyCheckFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	scan := legacyScan{fset: fset, fc: fc, file: file, reporter: reporter}
	var findings []finding.Finding
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || !testfunc.Covers(fc, file, fn) {
			continue
		}
		if !goast.IsDirectiveGroup(fn.Doc) {
			findings = append(findings, reporter.At(
				fc.Path,
				fset.Position(fn.Doc.Pos()).Line,
				fmt.Sprintf(
					"%s carries a doc comment; test functions and helpers carry no comments",
					fn.Name.Name,
				),
				goast.HintFor(fn.Doc, "delete it; the name carries what it does"),
			))
		}
		findings = append(findings, scan.body(fn)...)
	}
	return findings
}

func (scan legacyScan) body(fn *ast.FuncDecl) []finding.Finding {
	kind, _ := testfunc.Kind(scan.file, fn)
	var findings []finding.Finding
	for _, group := range legacyBodyComments(scan.file.Comments, fn) {
		if kind == testfunc.KindExample && legacyIsOutput(group) {
			continue
		}
		if goast.IsDirectiveGroup(group) {
			continue
		}
		findings = append(findings, scan.reporter.At(
			scan.fc.Path,
			scan.fset.Position(group.Pos()).Line,
			fmt.Sprintf(
				"comment inside %s; test functions and helpers carry no comments",
				fn.Name.Name,
			),
			goast.HintFor(group, "delete it; the name carries what it does"),
		))
	}
	return findings
}

func legacyIsOutput(group *ast.CommentGroup) bool {
	text := strings.ToLower(strings.TrimSpace(group.Text()))
	return strings.HasPrefix(text, "output:") || strings.HasPrefix(text, "unordered output:")
}

func legacyBodyComments(all []*ast.CommentGroup, fn *ast.FuncDecl) []*ast.CommentGroup {
	if fn.Body == nil {
		return nil
	}
	var groups []*ast.CommentGroup
	for _, group := range all {
		if group.Pos() > fn.Body.Pos() && group.End() < fn.Body.End() {
			groups = append(groups, group)
		}
	}
	return groups
}

func tuplesOf(found []finding.Finding) []string {
	tuples := make([]string, 0, len(found))
	for _, item := range found {
		tuples = append(tuples, fmt.Sprintf("%s|%d|%s|%s",
			item.File, item.Line, item.Message, item.Suggestion))
	}
	slices.Sort(tuples)
	return tuples
}

func oracleCorpus(t *testing.T) map[string][]byte {
	t.Helper()

	head := "package p\n\nimport \"testing\"\n\n"
	files := map[string][]byte{
		"doc_test.go": []byte(head + "// TestA does.\nfunc TestA(t *testing.T) {\n" +
			"\t// why\n\t_ = 1\n\t/* block\n\tcomment */\n\t_ = 2 // trailing\n}\n"),
		"example_test.go": []byte(head + "func ExampleA() {\n\t// note\n\t// Output:\n" +
			"\t// ok\n}\n\n// ExampleB.\nfunc ExampleB() {\n\t// Output:\n\t// ok\n}\n"),
		"direct_test.go": []byte(
			head + "//nolint:x // why\n// seeds.\nfunc seed(t *testing.T) {\n" +
				"\t//nolint:x // why\n}\n\n//go:noinline\nfunc plain(t *testing.T) {}\n",
		),
		"edge_test.go": []byte(head + "func TestB(t *testing.T) {\n}  // end of test\n\n" +
			"func helper(t *testing.T) { // open\n\t_ = 1\n}\n\nfunc other() {\n\t// plain\n}\n"),
	}
	walk := func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		skipped := []string{".git", "testdata", "generated"}
		if entry.IsDir() && slices.Contains(skipped, entry.Name()) {
			return filepath.SkipDir
		}
		if entry.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, readErr := os.ReadFile(path)
		files[path] = src
		return readErr
	}
	if err := filepath.WalkDir("../../../..", walk); err != nil || len(files) < 300 {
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
		fc := pass.FileChange{Path: path, Extension: ".go", IsTest: true}
		reporter := NewAnalyzer().reporter
		want := tuplesOf(legacyCheckFile(fset, fc, parsed, reporter))
		file, ok := summaries(path, src).Get(path)
		if !ok {
			t.Fatalf("no summary for %s", path)
		}
		got := tuplesOf(checkFile(fc, file, reporter))
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n ir     = %v\n legacy = %v", path, got, want)
		}
		total += len(want)
	}
	if total == 0 {
		t.Fatal("the corpus produced no findings")
	}
}
