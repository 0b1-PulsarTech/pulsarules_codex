package identifier

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gofixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()

	testCases := []struct {
		name   string
		ctx    *pass.Context
		expect int
	}{
		{
			name: "no cache and no files",
			ctx:  &pass.Context{},
		},
		{
			name: "non-go file skipped",
			ctx: &pass.Context{
				ChangedFiles: []pass.FileChange{{Path: "foo.md", Extension: ".md"}},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzer.Analyze(testCase.ctx)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d", len(got), testCase.expect)
			}
		})
	}
}

type checkFileTestCase struct {
	name   string
	source string
	expect int
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()

	testCases := append(checkFileNumberedCases(), checkFileNameShapeCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeSource(t, analyzer, testCase.source)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
		})
	}
}

func checkFileNumberedCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name:   "clean file",
			source: "package foo\nvar UserName string\n",
			expect: 0,
		},
		{
			name:   "numbered name with a bare-stem sibling",
			source: "package foo\nvar user string\nvar user1 string\n",
			expect: 1,
		},
		{
			name:   "numbered name with a counter sibling",
			source: "package foo\nvar user1 string\nvar user2 string\n",
			expect: 2,
		},
		{
			name:   "lone numbered name has nothing to count against",
			source: "package foo\nvar user1 string\n",
			expect: 0,
		},
		{
			name:   "a series is judged whole past the counter range",
			source: "package foo\nvar t02 int\nvar t04 int\nvar t08 int\n",
			expect: 3,
		},
		{
			name:   "one counter sibling does not make a wide number a series",
			source: "package foo\nvar sha1 string\nvar sha256 string\n",
			expect: 0,
		},
		{
			name:   "semantic number is never a counter",
			source: "package foo\nvar sha256 string\nvar limit32 int\nvar pow10 int\n",
			expect: 0,
		},
		{
			name:   "func param numbered with a sibling param",
			source: "package foo\nfunc f(x1 int, x2 int) {}\n",
			expect: 2,
		},
		{
			name:   "short var in assign with a sibling",
			source: "package foo\nfunc f() { x1 := 1; x2 := 2; _, _ = x1, x2 }\n",
			expect: 2,
		},
		{
			name:   "numbered receivers are never judged",
			source: "package foo\ntype T struct{}\nfunc (r1 *T) m() {}\nfunc (r2 *T) n() {}\n",
			expect: 0,
		},
		{
			name: "plain assignment is never judged",
			source: "package foo\nfunc f() { var x1, x2 int; x1 = 1; x2 = 2; " +
				"_, _ = x1, x2 }\n",
			expect: 2,
		},
	}
}

func checkFileNameShapeCases() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name:   "hungarian notation",
			source: "package foo\nvar strName string\n",
			expect: 1,
		},
		{
			name:   "acronym-initial name is not hungarian",
			source: "package foo\ntype IDSelector struct{}\ntype HTTPDoer interface{}\n",
			expect: 0,
		},
		{
			name:   "noise word",
			source: "package foo\nvar data string\n",
			expect: 1,
		},
		{
			name:   "noise word not prefix",
			source: "package foo\nvar tempFile string\n",
			expect: 0,
		},
		{
			name:   "underscore skipped",
			source: "package foo\nfunc f() { _ = 1 }\n",
			expect: 0,
		},
		{
			name: "a value named after the type it is built from is not noise",
			source: "package foo\n" +
				"func f() { manager := pkg.NewManager(); _ = manager }\n",
			expect: 0,
		},
		{
			name: "a noise word with no type behind it still fires",
			source: "package foo\n" +
				"func find() int { return 0 }\n" +
				"func f() { manager := find(); _ = manager }\n",
			expect: 1,
		},
		{
			name: "an exemption does not leak to another binding of the same name",
			source: "package foo\n" +
				"func f() { manager := pkg.NewManager(); _ = manager }\n" +
				"func g() { manager := find(); _ = manager }\n",
			expect: 1,
		},
		{
			name:   "a type declaration is judged on its own name",
			source: "package foo\ntype Data struct{}\n",
			expect: 1,
		},
	}
}

func analyzeSource(t *testing.T, analyzer *Analyzer, source string) []finding.Finding {
	t.Helper()

	fc := pass.FileChange{Path: "foo.go", Extension: ".go"}
	return checkFile(fc, summarize(t, "foo.go", source), analyzer.reporter)
}

type ruleCase struct {
	name   string
	path   string
	source string
	params pass.ParamSet
	want   []string
}

func runRuleCases(t *testing.T, rule string, testCases []ruleCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := ruleContext(t, testCase.path, testCase.source)
			ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				ID: {Enabled: true, Params: testCase.params},
			}}
			var got []string
			for _, hit := range NewAnalyzer().Analyze(ctx) {
				if hit.AnalyzerID == rule {
					got = append(got, strconv.Itoa(hit.Line)+" "+hit.Message)
				}
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("messages\n got %q\nwant %q", got, testCase.want)
			}
		})
	}
}

func ruleContext(t *testing.T, path, source string) *pass.Context {
	t.Helper()

	switch {
	case strings.HasSuffix(path, ".dart"):
		return dartfixture.Context(t, map[string]string{path: source})
	case !strings.HasSuffix(path, ".go"):
		return scriptfixture.Context(t, map[string]string{path: source})
	}
	cache := astcache.New()
	if _, err := cache.Parse(path, []byte(source)); err != nil {
		t.Fatalf("parse: %v", err)
	}
	return &pass.Context{
		Syntax:       gofixture.SummariesWithContent(t, cache, path, []byte(source)),
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
	}
}
