package controlflow

import (
	"cmp"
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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type elseTestCase struct {
	name   string
	source string
	expect int
}

func elseCases() []elseTestCase {
	return []elseTestCase{
		{
			name:   "clean if",
			source: "package foo\nfunc f() { if true { return }; x := 1; _ = x }\n",
			expect: 0,
		},
		{
			name: "else return",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else {\n" +
				"		return\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else panic",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else {\n" +
				"		panic(\"x\")\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else for loop",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else {\n" +
				"		for i := 0; i < 10; i++ {}\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else break",
			source: "package foo\n" +
				"func f() {\n" +
				"	for i := 0; i < 10; i++ {\n" +
				"		if true {\n" +
				"		} else {\n" +
				"			break\n" +
				"		}\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "else if no finding",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {\n" +
				"	} else if false {\n" +
				"		return\n" +
				"	}\n" +
				"}\n",
			expect: 0,
		},
	}
}

func TestCheckElses(t *testing.T) {
	t.Parallel()

	for _, testCase := range elseCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			runCheckFile(t, testCase.source, testCase.expect)
		})
	}
}

func runCheckFile(t *testing.T, source string, expect int) {
	t.Helper()

	dir := t.TempDir()
	path := filepath.Join(dir, "foo.go")
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	cache := astcache.New()
	file, err := cache.Parse(path, src)
	if err != nil {
		t.Fatal(err)
	}

	fc := pass.FileChange{Path: "foo.go", Extension: ".go"}
	got := checkElses(cache.FileSet(), fc, file, NewAnalyzer().elseReporter)
	total := 0
	for _, found := range got {
		total += len(found)
	}
	if total != expect {
		t.Fatalf("got %d findings, want %d: %v", len(got), expect, got)
	}
}

func TestExitMessage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name           string
		exit           syntax.Exit
		wantMessage    string
		wantSuggestion string
	}{
		{
			name:           "go panic",
			exit:           syntax.Exit{Kind: syntax.ExitPanic, Token: "panic"},
			wantMessage:    "else block contains panic; panic directly instead",
			wantSuggestion: "remove else and panic directly",
		},
		{
			name:           "throw names its own keyword",
			exit:           syntax.Exit{Kind: syntax.ExitPanic, Token: "throw"},
			wantMessage:    "else block contains throw; throw directly instead",
			wantSuggestion: "remove else and throw directly",
		},
		{
			name:           "branch token",
			exit:           syntax.Exit{Kind: syntax.ExitBranch, Token: "continue"},
			wantMessage:    "else block contains continue statement",
			wantSuggestion: "restructure to avoid branch inside else",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			message, suggestion := exitMessage(testCase.exit)
			if message != testCase.wantMessage || suggestion != testCase.wantSuggestion {
				t.Fatalf("exitMessage = %q, %q; want %q, %q",
					message, suggestion, testCase.wantMessage, testCase.wantSuggestion)
			}
		})
	}
}

func TestBodyExitElses(t *testing.T) {
	t.Parallel()

	for _, testCase := range elseCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := goContext(t, testCase.source)
			file, _ := ctx.Syntax.Get("foo.go")
			got := bodyExitElses(ctx.ChangedFiles[0], file, NewAnalyzer().elseReporter)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
		})
	}
}

func TestBodyExitElses_ReportsTheExitLine(t *testing.T) {
	t.Parallel()

	ctx := goContext(t, syntheticElses)
	file, _ := ctx.Syntax.Get("foo.go")
	elses := bodyExitElses(ctx.ChangedFiles[0], file, NewAnalyzer().elseReporter)
	lines := make([]int, 0, len(elses))
	for _, placed := range elses {
		lines = append(lines, placed.hit.Line)
	}
	if want := []int{7, 14, 20, 25}; !slices.Equal(lines, want) {
		t.Fatalf("lines = %v, want %v", lines, want)
	}
}

func legacyBodyExits(
	fset *token.FileSet, fc pass.FileChange, file *ast.File,
) []finding.Finding {
	var all []finding.Finding
	for _, found := range checkElses(fset, fc, file, NewAnalyzer().elseReporter) {
		all = append(all, found...)
	}
	return all
}

func legacyForbid(fset *token.FileSet, fc pass.FileChange, file *ast.File) []finding.Finding {
	return forbidGoElses(fset, fc, file, NewAnalyzer().elseReporter)
}

func irBodyExits(
	_ *token.FileSet, fc pass.FileChange, file *syntax.File,
) []finding.Finding {
	elses := bodyExitElses(fc, file, NewAnalyzer().elseReporter)
	hits := make([]finding.Finding, 0, len(elses))
	for _, placed := range elses {
		hits = append(hits, placed.hit)
	}
	return hits
}

func irForbid(_ *token.FileSet, fc pass.FileChange, file *syntax.File) []finding.Finding {
	return forbidSyntaxElses(fc, file, NewAnalyzer().elseReporter)
}

func sortedTuples(findings []finding.Finding) []string {
	tuples := make([]string, 0, len(findings))
	for _, hit := range findings {
		tuples = append(tuples, fmt.Sprintf(
			"%s|%s|%s|%d|%v|%s", hit.AnalyzerID, hit.RuleID, hit.File, hit.Line, hit.Severity,
			hit.Message,
		))
	}
	slices.SortFunc(tuples, cmp.Compare[string])
	return tuples
}

const syntheticElses = `package synthetic

func plain(a, b bool, items []int) int {
	if a {
	} else if b {
	} else {
		panic("x")
	}
	for range items {
		if a {
		} else {
			x := 1
			_ = x
			break
		}
	}
	if a {
		return 1
	} else {
		for range items {
		}
	}
	if b {
	} else {
		return 2
	}
	switch {
	case a:
		if b {
		} else {
			return 3
		}
	}
	_ = func() {
		if a {
		} else {
			return
		}
	}
	return 0
}

var hook = func(ok bool) {
	if ok {
	} else {
		return
	}
}
`

func goPaths(t *testing.T, first string) []string {
	t.Helper()

	paths := []string{first}
	walkErr := filepath.WalkDir("..", func(path string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && strings.HasSuffix(path, ".go") {
			paths = append(paths, path)
		}
		return err
	})
	if walkErr != nil {
		t.Fatalf("walk: %v", walkErr)
	}
	if len(paths) < 100 {
		t.Fatalf("oracle corpus has %d files, want at least 100", len(paths))
	}
	return paths
}

func oracleCorpus(t *testing.T) (*astcache.Cache, map[string]*syntax.File, []string) {
	t.Helper()

	paths := goPaths(t, "synthetic.go")
	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(paths))
	contents := map[string][]byte{"synthetic.go": []byte(syntheticElses)}
	for _, path := range paths {
		content, ok := contents[path]
		var err error
		if !ok {
			if content, err = os.ReadFile(path); err != nil {
				t.Fatalf("read %s: %v", path, err)
			}
		}
		if _, err = cache.Parse(path, content); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		sources = append(sources, syntax.Source{Path: path})
		contents[path] = content
	}
	read := func(path string) ([]byte, bool) { return contents[path], true }
	files, err := gosyntax.New(cache).Summarize(t.Context(), syntax.Corpus{
		Sources: sources, Read: read, Module: func() string { return "" },
	})
	if err != nil {
		t.Fatalf("summarize: %v", err)
	}
	return cache, files, paths
}

func TestElsesMatchLegacyGoWalk(t *testing.T) {
	t.Parallel()

	cache, files, paths := oracleCorpus(t)
	modes := []struct {
		name    string
		legacy  func(*token.FileSet, pass.FileChange, *ast.File) []finding.Finding
		current func(*token.FileSet, pass.FileChange, *syntax.File) []finding.Finding
	}{
		{name: "body exits", legacy: legacyBodyExits, current: irBodyExits},
		{name: "forbid_else", legacy: legacyForbid, current: irForbid},
	}
	for _, mode := range modes {
		legacy := make([]finding.Finding, 0, len(paths))
		current := make([]finding.Finding, 0, len(paths))
		for _, path := range paths {
			fc := pass.FileChange{Path: path, Extension: ".go"}
			legacy = append(legacy, mode.legacy(cache.FileSet(), fc, cache.Get(path))...)
			current = append(current, mode.current(cache.FileSet(), fc, files[path])...)
		}
		if len(legacy) == 0 {
			t.Fatalf(
				"%s: oracle corpus yields no findings; the comparison proves nothing",
				mode.name,
			)
		}
		if !slices.Equal(sortedTuples(legacy), sortedTuples(current)) {
			t.Fatalf("%s: IR findings differ from the go/ast walk", mode.name)
		}
	}
}

func checkElses(
	fset *token.FileSet,
	fc pass.FileChange,
	file *ast.File,
	reporter finding.Reporter,
) map[int][]finding.Finding {
	findings := map[int][]finding.Finding{}
	blockIdx := 0
	emit := func(pos token.Pos, msg, suggestion string) {
		findings[blockIdx] = append(
			findings[blockIdx],
			reporter.At(fc.Path, fset.Position(pos).Line, msg, suggestion),
		)
	}
	goast.WalkFile(file, goast.Visitor{
		Block: func(*ast.BlockStmt, int) { blockIdx++ },
		Else:  func(block *ast.BlockStmt) { checkElseBlock(block, emit) },
	})
	return findings
}

func checkElseBlock(
	block *ast.BlockStmt,
	emit func(token.Pos, string, string),
) {
	for _, stmt := range block.List {
		switch typed := stmt.(type) {
		case *ast.ReturnStmt:
			emit(
				typed.Return,
				"else block contains return; use early return instead",
				"remove else and return directly",
			)
			return
		case *ast.ExprStmt:
			if call, ok := typed.X.(*ast.CallExpr); ok {
				if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "panic" {
					emit(
						typed.Pos(),
						"else block contains panic; panic directly instead",
						"remove else and panic directly",
					)
					return
				}
			}
		case *ast.ForStmt, *ast.RangeStmt:
			emit(
				typed.Pos(),
				"else block contains loop; restructure to avoid else",
				"move loop out of else or invert the condition",
			)
			return
		case *ast.BranchStmt:
			emit(
				typed.Pos(),
				fmt.Sprintf("else block contains %s statement", typed.Tok),
				"restructure to avoid branch inside else",
			)
			return
		}
	}
}

func forbidGoElses(
	fset *token.FileSet,
	fc pass.FileChange,
	file *ast.File,
	reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		if ifStmt, ok := node.(*ast.IfStmt); ok && ifStmt.Else != nil {
			findings = append(findings, reporter.At(
				fc.Path,
				fset.Position(ifStmt.Else.Pos()).Line,
				forbidElseMessage,
				forbidElseSuggestion,
			))
		}
		return true
	})
	return findings
}
