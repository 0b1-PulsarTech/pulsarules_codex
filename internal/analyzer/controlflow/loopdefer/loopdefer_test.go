package loopdefer

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name, path, body string
		want             []int
	}{
		{
			"defer in range loop",
			"",
			"func run(paths []string) {\nfor _, path := range paths {\ndefer closeFile(path)\n}\n}\n",
			[]int{5},
		},
		{
			"defer in for loop",
			"",
			"func run() {\nfor index := 0; index < 3; index++ {\ndefer cleanup()\n}\n}\n",
			[]int{5},
		},
		{"defer inside if in loop", "", rangeBody("if ok {\ndefer cleanup()\n}\n"), []int{6}},
		{
			"defer in switch in loop",
			"",
			rangeBody("switch {\ncase ok:\ndefer cleanup()\n}\n"),
			[]int{7},
		},
		{
			"defer inside select in loop",
			"",
			rangeBody("select {\ndefault:\ndefer cleanup()\n}\n"),
			[]int{7},
		},
		{"defer inside block in loop", "", rangeBody("{\ndefer cleanup()\n}\n"), []int{6}},
		{
			"defer inside infinite loop",
			"",
			"func run() {\nfor {\ndefer cleanup()\n}\n}\n",
			[]int{5},
		},
		{"two defers in one loop", "", rangeBody("defer first()\ndefer second()\n"), []int{5, 6}},
		{
			"two equal defers on one line",
			"",
			rangeBody("defer cleanup(); defer cleanup()\n"),
			[]int{5, 5},
		},
		{
			"dot import reports one finding",
			"",
			"import . \"os\"\n\nfunc run(paths []string) {\nfor range paths {\ndefer Remove(\"x\")\n}\n}\n",
			[]int{7},
		},
		{
			"dot import two equal defers",
			"",
			"import . \"os\"\n\nfunc run(paths []string) {\nfor range paths {\ndefer Remove(\"x\"); defer Remove(\"x\")\n}\n}\n",
			[]int{7, 7},
		},
		{"test file is judged", "foo_test.go", rangeBody("defer cleanup()\n"), []int{5}},
		{
			"defer inside nested loop is flagged",
			"",
			rangeBody("for range second {\ndefer cleanup()\nbreak\n}\n"),
			[]int{6},
		},
		{"defer in loop last statement return", "", rangeBody("defer cleanup()\nreturn\n"), nil},
		{
			"defer in loop last statement panic",
			"",
			rangeBody("defer cleanup()\npanic(\"boom\")\n"),
			nil,
		},
		{"defer in loop last statement break", "", rangeBody("defer cleanup()\nbreak\n"), nil},
		{"defer in closure inside loop", "", rangeBody("func() {\ndefer cleanup()\n}()\n"), nil},
		{
			"defer in goroutine closure inside loop",
			"",
			rangeBody("go func() {\ndefer cleanup()\n}()\n"),
			nil,
		},
		{
			"defer in closure passed to call",
			"",
			rangeBody("call(func() {\ndefer cleanup()\n})\n"),
			nil,
		},
		{
			"defer before loop",
			"",
			"func run(paths []string) {\ndefer cleanup()\nfor range paths {\n}\n}\n",
			nil,
		},
		{
			"defer after loop",
			"",
			"func run(paths []string) {\nfor range paths {\n}\ndefer cleanup()\n}\n",
			nil,
		},
		{
			"break inside switch as last statement",
			"",
			rangeBody("defer cleanup()\nswitch {\ncase ok:\nbreak\n}\n"),
			[]int{5},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeBody(t, testCase.path, testCase.body)
			lines := make([]int, 0, len(got))
			for _, hit := range got {
				lines = append(lines, hit.Line)
			}
			if !slices.Equal(lines, testCase.want) {
				t.Fatalf("lines got %v, want %v: %v", lines, testCase.want, got)
			}
		})
	}
}

func rangeBody(content string) string {
	return "func run(paths []string) {\nfor range paths {\n" + content + "}\n}\n"
}

func TestAnalyzeReportsLineMessageAndSuggestion(t *testing.T) {
	t.Parallel()

	source := "package p\n\nfunc run(paths []string) {\n\tfor _, path := range paths {\n\t\tdefer closeFile(path)\n\t}\n}\n"
	got := analyzeSource(t, "foo.go", source)
	if len(got) != 1 {
		t.Fatalf("got %v, want one finding", got)
	}
	want := finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityWarning,
		Category:   finding.CatAST,
		File:       "foo.go",
		Line:       5,
		Message:    "defer in a loop body runs when the function returns, not after each pass",
		Suggestion: "move the loop body to its own function so the defer runs once per pass",
	}
	if got[0] != want {
		t.Fatalf("finding = %+v, want %+v", got[0], want)
	}
}

func TestAnalyzeSkipsNonGoFiles(t *testing.T) {
	t.Parallel()
	source := "def run(paths):\n    for path in paths:\n        pass\n"
	if got := analyzeSource(t, "foo.py", source); len(got) != 0 {
		t.Fatalf("got %v, want none in a non-Go file", got)
	}
}

func analyzeBody(t *testing.T, path, body string) []finding.Finding {
	t.Helper()

	if path == "" {
		path = "foo.go"
	}
	return analyzeSource(t, path, "package p\n\n"+body)
}

func analyzeSource(t *testing.T, path, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if filepath.Ext(path) == ".go" {
		if _, err := cache.Parse(path, []byte(source)); err != nil {
			t.Fatal(err)
		}
	}
	read := func(string) ([]byte, bool) { return nil, true }
	summaries := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: path}}, Read: read,
			Module: func() string { return "" },
		},
	)
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax:       summaries,
		ChangedFiles: []pass.FileChange{{Path: path, Extension: filepath.Ext(path)}},
	})
}
