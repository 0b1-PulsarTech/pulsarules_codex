package complexity

import (
	"context"
	"go/ast"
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
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
			name: "no cache",
			ctx:  &pass.Context{},
		},
		{
			name: "non-go file skipped",
			ctx: &pass.Context{
				ASTCache:     astcache.New(),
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

func TestDescribe_NeedsFlagFactsForReporting(t *testing.T) {
	t.Parallel()

	const want = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags
	if got := Describe().Needs; got != want {
		t.Fatalf("Needs = %v, want %v", got.Names(), want.Names())
	}
}

type bareProvider struct{ caps syntax.Caps }

func (bareProvider) Languages() []language.ID { return []language.ID{language.Dart} }

func (provider bareProvider) Summarize(
	_ context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	files := map[string]*syntax.File{}
	for _, src := range corpus.Sources {
		files[src.Path] = &syntax.File{
			Path:     src.Path,
			Language: language.Dart,
			Caps:     provider.caps,
			Functions: []syntax.Function{
				{Name: "wide", Line: 3, BodyStart: 3, BodyEnd: 4, Params: 9},
			},
		}
	}
	return files, nil
}

func TestAnalyze_FrontEndWithoutFlagFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		caps syntax.Caps
		want []string
	}{
		{
			name: "functions and params are enough for the thresholds",
			caps: syntax.CapFunctions | syntax.CapParams,
			want: []string{"wide has 9 parameters, max 5"},
		},
		{name: "no params fact means no findings", caps: syntax.CapFunctions},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			read := func(string) ([]byte, bool) { return nil, true }
			ctx := &pass.Context{
				ChangedFiles: []pass.FileChange{{Path: "lib/a.dart", Extension: ".dart"}},
				Syntax: syntax.NewCache(
					[]syntax.Provider{bareProvider{caps: testCase.caps}},
					syntax.Corpus{Sources: []syntax.Source{{Path: "lib/a.dart"}}, Read: read},
				),
			}
			if got := analyzeMessages(ctx); !slices.Equal(got, testCase.want) {
				t.Fatalf("messages = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_HonoursConfiguredThresholds(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()
	cache, path := fourLineFixture(t)

	ctx := &pass.Context{
		ASTCache:     cache,
		Syntax:       summaries(cache, path),
		ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
	}
	if got := len(analyzer.Analyze(ctx)); got != 0 {
		t.Fatalf("expected 0 findings against the default threshold, got %d", got)
	}

	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		"complexity": {Params: map[string]any{"max_func_lines": 1}},
	}}
	got := analyzer.Analyze(ctx)
	if !hasFuncLinesFinding(got) {
		t.Fatalf("a configured max_func_lines=1 should report the 4-line func, got %+v", got)
	}
}

func TestAnalyze_HonoursConfiguredSeverity(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()
	cache, path := fourLineFixture(t)
	changedFiles := []pass.FileChange{{Path: path, Extension: ".go"}}

	testCases := []struct {
		name   string
		config *pass.AnalysisConfig
		want   finding.Severity
	}{
		{
			name: "default severity is warning",
			config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
				"complexity": {Params: map[string]any{"max_func_lines": 1}},
			}},
			want: finding.SeverityWarning,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzer.Analyze(&pass.Context{
				ASTCache:     cache,
				Syntax:       summaries(cache, path),
				ChangedFiles: changedFiles,
				Config:       testCase.config,
			})
			if !hasFuncLinesFinding(got) {
				t.Fatalf("expected a func-lines finding, got %+v", got)
			}
			if got[0].Severity != testCase.want {
				t.Fatalf("Severity = %v, want %v", got[0].Severity, testCase.want)
			}
		})
	}
}

func TestAnalyze_DefaultSeverityPerFinding(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   finding.Severity
	}{
		{
			name:   "flag argument is warning",
			source: "package foo\nfunc f(on bool) {\n\tif on {\n\t}\n}\n",
			want:   finding.SeverityWarning,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "foo.go")
			cache := astcache.New()
			if _, err := cache.Parse(path, []byte(testCase.source)); err != nil {
				t.Fatalf("parse source: %v", err)
			}
			got := NewAnalyzer().Analyze(&pass.Context{
				ASTCache:     cache,
				Syntax:       summaries(cache, path),
				ChangedFiles: []pass.FileChange{{Path: path, Extension: ".go"}},
			})
			if len(got) != 1 || got[0].Severity != testCase.want {
				t.Fatalf("findings = %+v, want exactly one at %v", got, testCase.want)
			}
		})
	}
}

func fourLineFixture(t *testing.T) (*astcache.Cache, string) {
	t.Helper()

	path := filepath.Join(t.TempDir(), "foo.go")
	src := []byte("package foo\nfunc f() {\n\tx := 1\n\t_ = x\n}\n")
	if err := os.WriteFile(path, src, 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	cache := astcache.New()
	if _, err := cache.Parse(path, src); err != nil {
		t.Fatalf("parse source: %v", err)
	}
	return cache, path
}

func hasFuncLinesFinding(findings []finding.Finding) bool {
	for _, hit := range findings {
		if strings.Contains(hit.Message, "is 4 lines, max 1") {
			return true
		}
	}
	return false
}

func TestCheckFile(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()
	th := thresholds{
		maxComplexity: defaultMaxComplexity,
		maxFuncLines:  defaultMaxFuncLines,
		maxParams:     defaultMaxParams,
		warnReporter:  analyzer.warnReporter,
	}

	for _, testCase := range checkFileTestCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			cache, file := parseSourceFile(t, testCase.source)
			fc := pass.FileChange{Path: "foo.go", Extension: ".go"}
			path := cache.FileSet().Position(file.Pos()).Filename
			summary := summaries(cache, path)
			neutral, _ := summary.Get(path)
			got := th.checkFile(fc, neutral)
			if len(got) != testCase.expect {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.expect, got)
			}
		})
	}
}

type checkFileTestCase struct {
	name   string
	source string
	expect int
}

func checkFileTestCases() []checkFileTestCase {
	cases := checkFileCasesThresholds()
	cases = append(cases, checkFileCasesFlagArgs()...)
	return cases
}

func checkFileCasesThresholds() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name:   "simple func no findings",
			source: "package foo\nfunc f() { x := 1; _ = x }\n",
			expect: 0,
		},
		{
			name: "flag argument detected",
			source: "package foo\n" +
				"func f(verbose bool) {\n" +
				"	_ = verbose\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "many params detected",
			source: "package foo\n" +
				"func f(a, b, c, d, e, f2 int) {\n" +
				"	_ = a; _ = b; _ = c; _ = d; _ = e; _ = f2\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "complexity high",
			source: "package foo\n" +
				"func f() {\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"	if true {}\n" +
				"}\n",
			expect: 1,
		},
	}
}

func checkFileCasesFlagArgs() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "fallback bool parameter not flagged as a flag argument",
			source: "package foo\n" +
				"func f(key string, fallback bool) bool {\n" +
				"	_ = key\n" +
				"	return fallback\n" +
				"}\n",
			expect: 0,
		},
	}
}

func summaries(cache *astcache.Cache, path string) *syntax.Cache {
	read := func(string) ([]byte, bool) { return nil, true }
	return syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
}

func parseSourceFile(t *testing.T, source string) (*astcache.Cache, *ast.File) {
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
	return cache, file
}

type summaryCase struct {
	name string
	fn   syntax.Function
	test bool
	want []string
}

func summaryCases() []summaryCase {
	return []summaryCase{
		{name: "within limits", fn: syntax.Function{Name: "ok", BodyStart: 1, BodyEnd: 5}},
		{
			name: "every threshold breached",
			fn: syntax.Function{
				Name: "big", Line: 3, BodyStart: 3, BodyEnd: 100, Params: 6, Complexity: 16,
			},
			want: []string{
				"big has cyclomatic complexity 16, max 15",
				"big is 98 lines, max 80",
				"big has 6 parameters, max 5",
			},
		},
		{
			name: "test file relaxes only the length",
			fn:   syntax.Function{Name: "tbl", BodyStart: 1, BodyEnd: 100},
			test: true,
		},
		{
			name: "nested function is skipped",
			fn:   syntax.Function{Name: "lit", BodyStart: 1, BodyEnd: 200, Nested: true},
		},
		{
			name: "test container skips only the length",
			fn:   syntax.Function{Name: "main", BodyStart: 1, BodyEnd: 200, TestContainer: true},
		},
		{
			name: "test container keeps complexity and params",
			fn: syntax.Function{
				Name: "main", BodyStart: 1, BodyEnd: 200, TestContainer: true,
				Params: 6, Complexity: 16,
			},
			want: []string{
				"main has cyclomatic complexity 16, max 15",
				"main has 6 parameters, max 5",
			},
		},
	}
}

func TestCheckFile_SummaryFromAnyLanguage(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()
	th := thresholds{
		maxComplexity: defaultMaxComplexity,
		maxFuncLines:  defaultMaxFuncLines,
		maxParams:     defaultMaxParams,
		warnReporter:  analyzer.warnReporter,
	}
	for _, testCase := range summaryCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fc := pass.FileChange{Path: "a.dart", IsTest: testCase.test}
			got := th.checkFile(fc, &syntax.File{Functions: []syntax.Function{testCase.fn}})
			messages := make([]string, 0, len(got))
			for _, hit := range got {
				messages = append(messages, hit.Message)
			}
			if !slices.Equal(messages, testCase.want) {
				t.Fatalf("messages = %q, want %q", messages, testCase.want)
			}
		})
	}
}
