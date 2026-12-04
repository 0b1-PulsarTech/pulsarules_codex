package complexity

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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestCheckFlags(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		flags []syntax.Param
		want  []string
	}{
		{
			name:  "bool parameter is a flag argument",
			flags: []syntax.Param{{Name: "verbose", Line: 4}},
			want:  []string{"4:flag argument \"verbose\" in run"},
		},
		{
			name: "value-like names are exempt",
			flags: []syntax.Param{
				{Name: "fallback", Line: 3},
				{Name: "def", Line: 3},
				{Name: "defaultValue", Line: 3},
				{Name: "dryRun", Line: 5},
			},
			want: []string{"5:flag argument \"dryRun\" in run"},
		},
		{
			name: "named bool reads at the call site and is not flagged",
			flags: []syntax.Param{
				{Name: "force", Line: 3, Named: true},
				{Name: "on", Line: 4},
			},
			want: []string{"4:flag argument \"on\" in run"},
		},
		{name: "no flags"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			reporter := finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)
			fn := syntax.Function{Name: "run", Flags: testCase.flags}
			var got []string
			for _, hit := range checkFlags(pass.FileChange{Path: "a.dart"}, fn, reporter) {
				if hit.RuleID != "flag-arguments" {
					t.Errorf("RuleID = %q, want flag-arguments", hit.RuleID)
				}
				got = append(got, fmt.Sprintf("%d:%s", hit.Line, hit.Message))
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCheckFlagArguments(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "bool parameter is a flag argument",
			source: "package foo\n\nfunc run(verbose bool) {}\n",
			want:   []string{"flag argument \"verbose\" in run"},
		},
		{
			name:   "value-like bool name is exempt",
			source: "package foo\n\nfunc run(fallback bool) {}\n",
		},
		{
			name:   "no parameters",
			source: "package foo\n\nfunc run() {}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cache, file := parseSourceFile(t, testCase.source)
			fn, isFunc := file.Decls[0].(*ast.FuncDecl)
			if !isFunc {
				t.Fatal("first declaration is not a function")
			}
			reporter := finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)
			fileChange := pass.FileChange{Path: "foo.go"}
			findings := checkFlagArguments(cache.FileSet(), fileChange, fn, reporter)
			if len(findings) != len(testCase.want) {
				t.Fatalf("got %d findings, want %d", len(findings), len(testCase.want))
			}
			for index, hit := range findings {
				if hit.Message != testCase.want[index] {
					t.Errorf("message = %q, want %q", hit.Message, testCase.want[index])
				}
				if hit.RuleID != "flag-arguments" {
					t.Errorf("RuleID = %q, want flag-arguments", hit.RuleID)
				}
			}
		})
	}
}

func syntheticGo() string {
	return `package synthetic

import "strconv"

const limit = 7

var table = []int{3, 4}

func run(a, b bool, c int,
	dryRun bool, fallback bool, rest ...bool) int {
	const inner = 99
	value, _ := strconv.ParseInt("5", 10, 64)
	mode := 0o755
	_ = func() int { return 42 }
	return int(value) + mode + 300 + c
}

type holder struct{}

func (holder) check(on bool) float64 { return 2.5 + 3.75 }

func stub(flag bool)
`
}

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
	contents := map[string][]byte{"synthetic.go": []byte(syntheticGo())}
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

func TestFlagsMatchLegacyGoWalk(t *testing.T) {
	t.Parallel()

	cache, files, paths := oracleCorpus(t)
	reporter := finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)
	var legacy, current []finding.Finding
	for _, path := range paths {
		fc := pass.FileChange{Path: path, Extension: ".go"}
		for _, fn := range bodyDecls(cache.Get(path)) {
			legacy = append(legacy, checkFlagArguments(cache.FileSet(), fc, fn, reporter)...)
		}
		for _, fn := range files[path].Functions {
			current = append(current, checkFlags(fc, fn, reporter)...)
		}
	}
	if len(legacy) == 0 {
		t.Fatal("oracle corpus yields no flag arguments; the comparison proves nothing")
	}
	if !slices.Equal(sortedTuples(legacy), sortedTuples(current)) {
		t.Fatalf("IR flag findings differ from the go/ast walk:\n%q\n%q",
			sortedTuples(legacy), sortedTuples(current))
	}
}

func bodyDecls(file *ast.File) []*ast.FuncDecl {
	var decls []*ast.FuncDecl
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Body != nil {
			decls = append(decls, fn)
		}
	}
	return decls
}

func isBoolType(expr ast.Expr) bool {
	id, ok := expr.(*ast.Ident)
	return ok && id.Name == "bool"
}

func checkFlagArguments(
	fset *token.FileSet,
	fc pass.FileChange,
	fn *ast.FuncDecl,
	reporter finding.Reporter,
) []finding.Finding {
	const flagArgumentsRule = "flag-arguments"
	if fn.Type.Params == nil {
		return nil
	}
	var findings []finding.Finding
	for _, field := range fn.Type.Params.List {
		if !isBoolType(field.Type) {
			continue
		}
		for _, id := range field.Names {
			if isValueArgName(id.Name) {
				continue
			}
			hit := reporter.At(
				fc.Path,
				fset.Position(id.NamePos).Line,
				fmt.Sprintf("flag argument %q in %s", id.Name, fn.Name.Name),
				"split into two functions or use a typed enum",
			)
			hit.RuleID = flagArgumentsRule
			findings = append(findings, hit)
		}
	}
	return findings
}
