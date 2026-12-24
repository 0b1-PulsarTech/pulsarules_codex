package shadowing

import (
	"go/types"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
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
				Syntax:       syntax.NewCache(nil, syntax.Corpus{}),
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

func TestCheckFile(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()

	for _, testCase := range checkFileTestCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			runCheckFile(t, analyzer, testCase)
		})
	}
}

type checkFileTestCase struct {
	name      string
	source    string
	expect    int
	wantReuse int
}

func checkFileTestCases() []checkFileTestCase {
	cases := append(checkFileCasesBasics(), checkFileCasesExtra()...)
	return append(cases, checkFileCasesPinned()...)
}

func checkFileCasesBasics() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name:   "no shadowing",
			source: "package foo\nfunc f() { x := 1; _ = x }\n",
			expect: 0,
		},
		{
			name: "block shadows outer var",
			source: "package foo\n" +
				"func f() {\n" +
				"	x := 1\n" +
				"	{\n" +
				"		x := 2\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "if shadows outer var",
			source: "package foo\n" +
				"func f() {\n" +
				"	x := 1\n" +
				"	if true {\n" +
				"		x := 2\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "for shadows outer var",
			source: "package foo\n" +
				"func f() {\n" +
				"	x := 1\n" +
				"	for i := 0; i < 10; i++ {\n" +
				"		x := 2\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "param reused in block",
			source: "package foo\n" +
				"func f(x int) {\n" +
				"	{\n" +
				"		x := 2\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
	}
}

func checkFileCasesPinned() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "shadowing exempts ok",
			source: "package foo\n" +
				"func f(ok bool) {\n" +
				"	if ok {\n" +
				"		ok := 1\n" +
				"		_ = ok\n" +
				"	}\n" +
				"}\n",
		},
		{
			name: "short-decl-reuse still reports ok",
			source: "package foo\n" +
				"func f(ok bool) {\n" +
				"	ok, count := true, 1\n" +
				"	_, _ = ok, count\n" +
				"}\n",
			wantReuse: 1,
		},
		{
			name: "each function reports its own err reuse",
			source: "package foo\n" +
				"func first() (err error) {\n" +
				"	count, err := 1, nil\n" +
				"	_ = count\n" +
				"	return err\n" +
				"}\n" +
				"func second() (err error) {\n" +
				"	count, err := 1, nil\n" +
				"	_ = count\n" +
				"	return err\n" +
				"}\n",
			wantReuse: 2,
		},
		{
			name: "a labeled loop body is walked",
			source: "package foo\n" +
				"func f(v int) {\n" +
				"loop:\n" +
				"	for {\n" +
				"		v := 1\n" +
				"		_ = v\n" +
				"		break loop\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
	}
}

func checkFileCasesExtra() []checkFileTestCase {
	return []checkFileTestCase{
		{
			name: "builtin shadowed",
			source: "package foo\n" +
				"func f() {\n" +
				"	len := 1\n" +
				"	_ = len\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "if init shadowed param",
			source: "package foo\n" +
				"func f(x int) {\n" +
				"	if x := 1; true {\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "range shadowed param",
			source: "package foo\n" +
				"func f(x int) {\n" +
				"	for x := range []int{1, 2} {\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			expect: 1,
		},
		{
			name: "a parameter named like its function is not a shadow",
			source: "package foo\n" +
				"type T struct{}\n" +
				"func (T) month(month int) int {\n" +
				"	return month\n" +
				"}\n",
			expect: 0,
		},
		{
			name: "underscore not flagged",
			source: "package foo\n" +
				"func f() {\n" +
				"	_ := 1\n" +
				"	_ = 2\n" +
				"}\n",
			expect: 0,
		},
	}
}

func TestCheckFileMessage(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()

	testCases := []struct {
		name   string
		source string
		want   string
	}{
		{
			name: "variable shadow message names outer variable once",
			source: "package foo\n" +
				"func f() {\n" +
				"	x := 1\n" +
				"	{\n" +
				"		x := 2\n" +
				"		_ = x\n" +
				"	}\n" +
				"}\n",
			want: `"x" shadows an outer variable`,
		},
		{
			name: "builtin shadow message names outer builtin",
			source: "package foo\n" +
				"func f() {\n" +
				"	len := 1\n" +
				"	_ = len\n" +
				"}\n",
			want: `"len" shadows an outer builtin`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeMessage(t, analyzer, testCase.source)
			if got != testCase.want {
				t.Fatalf("message = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCheckFileUniverse(t *testing.T) {
	t.Parallel()

	analyzer := NewAnalyzer()
	for _, name := range types.Universe.Names() {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			source := "package foo\nfunc f() {\n\t" + name + " := 1\n\t_ = " + name + "\n}\n"
			want := `"` + name + `" shadows an outer builtin`
			if got := analyzeMessage(t, analyzer, source); got != want {
				t.Fatalf("message = %q, want %q", got, want)
			}
		})
	}
}

func TestCheckFileHint(t *testing.T) {
	t.Parallel()

	const (
		rename = `rename the inner "num" to avoid shadowing`
		keep   = `keep the copy and rename it to avoid shadowing, for example numSnapshot := num`
	)
	testCases := []struct {
		name      string
		statement string
		want      string
	}{
		{name: "self copy", statement: "num := num", want: keep},
		{name: "self copy beside another value", statement: "num, other := num, 2", want: keep},
		{
			name:      "self copy in an if initialiser",
			statement: "if num := num; num > 0 {}",
			want:      keep,
		},
		{name: "a derived value", statement: "num := num + 1", want: rename},
		{name: "another variable", statement: "num := held", want: rename},
		{name: "one call for two names", statement: "num, other := split(num)", want: rename},
		{name: "swapped names", statement: "other, num := num, other", want: rename},
		{
			name:      "a self copy of a builtin stays a builtin shadow",
			statement: "len := len",
			want:      `rename the inner "len" to avoid shadowing`,
		},
	}
	analyzer := NewAnalyzer()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := "package foo\nfunc f() {\n\tnum := 1\n\t{\n\t\t" + testCase.statement +
				"\n\t}\n}\n"
			got := analyzer.Analyze(goContext(t, source))
			if len(got) != 1 {
				t.Fatalf("got %d findings, want 1: %v", len(got), got)
			}
			if got[0].Suggestion != testCase.want {
				t.Fatalf("hint = %q, want %q", got[0].Suggestion, testCase.want)
			}
		})
	}
}

func analyzeMessage(t *testing.T, analyzer *Analyzer, source string) string {
	t.Helper()

	got := analyzer.Analyze(goContext(t, source))
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1: %v", len(got), got)
	}
	return got[0].Message
}

func runCheckFile(t *testing.T, analyzer *Analyzer, testCase checkFileTestCase) {
	t.Helper()

	shadows, reuses := countByRule(t, analyzer, testCase.source)
	if shadows != testCase.expect {
		t.Errorf("got %d shadowing findings, want %d", shadows, testCase.expect)
	}
	if reuses != testCase.wantReuse {
		t.Errorf("got %d short-decl-reuse findings, want %d", reuses, testCase.wantReuse)
	}
}

func countByRule(t *testing.T, analyzer *Analyzer, source string) (shadows, reuses int) {
	t.Helper()

	for _, hit := range analyzer.Analyze(goContext(t, source)) {
		if hit.Severity != finding.SeverityWarning {
			t.Fatalf("%s severity = %v, want warning", hit.AnalyzerID, hit.Severity)
		}
		switch hit.AnalyzerID {
		case ID:
			shadows++
		case reuseID:
			reuses++
			if hit.RuleID != "named-returns" {
				t.Fatalf("reuse RuleID = %q, want named-returns", hit.RuleID)
			}
		default:
			t.Fatalf("unexpected analyzer id %q", hit.AnalyzerID)
		}
	}
	return shadows, reuses
}
