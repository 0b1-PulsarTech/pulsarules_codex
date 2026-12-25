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
		name string
		path string
		body string
		want []int
	}{
		{
			name: "defer in range loop",
			body: "func run(paths []string) {\n\tfor _, path := range paths {\n\t\tdefer closeFile(path)\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "defer in for loop",
			body: "func run() {\n\tfor index := 0; index < 3; index++ {\n\t\tdefer cleanup()\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "defer inside if in loop",
			body: "func run(paths []string, ok bool) {\n\tfor range paths {\n\t\tif ok {\n\t\t\tdefer cleanup()\n\t\t}\n\t}\n}\n",
			want: []int{6},
		},
		{
			name: "defer inside switch in loop",
			body: "func run(paths []string, ok bool) {\n\tfor range paths {\n\t\tswitch {\n\t\tcase ok:\n\t\t\tdefer cleanup()\n\t\t}\n\t}\n}\n",
			want: []int{7},
		},
		{
			name: "defer inside select in loop",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tselect {\n\t\tdefault:\n\t\t\tdefer cleanup()\n\t\t}\n\t}\n}\n",
			want: []int{7},
		},
		{
			name: "defer inside block in loop",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\t{\n\t\t\tdefer cleanup()\n\t\t}\n\t}\n}\n",
			want: []int{6},
		},
		{
			name: "defer inside infinite loop",
			body: "func run() {\n\tfor {\n\t\tdefer cleanup()\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "two defers in one loop",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tdefer first()\n\t\tdefer second()\n\t}\n}\n",
			want: []int{5, 6},
		},
		{
			name: "dot import reports one finding",
			body: "import . \"os\"\n\nfunc run(paths []string) {\n\tfor range paths {\n\t\tdefer Remove(\"x\")\n\t}\n}\n",
			want: []int{7},
		},
		{
			name: "test file is judged",
			path: "foo_test.go",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tdefer cleanup()\n\t}\n}\n",
			want: []int{5},
		},
		{
			name: "defer inside nested loop is flagged",
			body: "func run(first []string, second []string) {\n\tfor range first {\n\t\tfor range second {\n\t\t\tdefer cleanup()\n\t\t\tbreak\n\t\t}\n\t}\n}\n",
			want: []int{6},
		},
		{
			name: "defer in loop last statement return",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tdefer cleanup()\n\t\treturn\n\t}\n}\n",
		},
		{
			name: "defer in loop last statement panic",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tdefer cleanup()\n\t\tpanic(\"boom\")\n\t}\n}\n",
		},
		{
			name: "defer in loop last statement break",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tdefer cleanup()\n\t\tbreak\n\t}\n}\n",
		},
		{
			name: "defer in closure inside loop",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tfunc() {\n\t\t\tdefer cleanup()\n\t\t}()\n\t}\n}\n",
		},
		{
			name: "defer in goroutine closure inside loop",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tgo func() {\n\t\t\tdefer cleanup()\n\t\t}()\n\t}\n}\n",
		},
		{
			name: "defer in closure passed to call",
			body: "func run(paths []string) {\n\tfor range paths {\n\t\tcall(func() {\n\t\t\tdefer cleanup()\n\t\t})\n\t}\n}\n",
		},
		{
			name: "defer before loop",
			body: "func run(paths []string) {\n\tdefer cleanup()\n\tfor range paths {\n\t}\n}\n",
		},
		{
			name: "defer after loop",
			body: "func run(paths []string) {\n\tfor range paths {\n\t}\n\tdefer cleanup()\n}\n",
		},
		{
			name: "break inside switch as last statement",
			body: "func run(paths []string, ok bool) {\n\tfor range paths {\n\t\tdefer cleanup()\n\t\tswitch {\n\t\tcase ok:\n\t\t\tbreak\n\t\t}\n\t}\n}\n",
			want: []int{5},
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
