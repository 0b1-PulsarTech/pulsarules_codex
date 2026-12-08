package emptywrap

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func analyzeAt(t *testing.T, name, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(name, []byte(source)); err != nil {
		t.Fatal(err)
	}
	read := func(string) ([]byte, bool) { return nil, true }
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: name}}, Read: read,
			Module: func() string { return "" },
		},
	)
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax: units,
		ChangedFiles: []pass.FileChange{{
			Path: name, Extension: ".go", IsTest: strings.HasSuffix(name, "_test.go"),
		}},
	})
}

func sourceOf(imports, body string) string {
	return "package acme\n\nimport (\n" + imports + ")\n\nfunc run() error {\n" + body + "\n}\n"
}

func TestAnalyzeGo(t *testing.T) {
	t.Parallel()

	const fmtImport = "\t\"fmt\"\n"
	testCases := []struct {
		name    string
		imports string
		body    string
		want    int
	}{
		{"bare wrap verb", fmtImport, `return fmt.Errorf("%w", err)`, 1},
		{"whitespace around verb", fmtImport, `return fmt.Errorf(" %w ", err)`, 1},
		{"raw string", fmtImport, "return fmt.Errorf(`%w`, err)", 1},
		{"call as cause", fmtImport, `return fmt.Errorf("%w", load())`, 1},
		{"verb with context", fmtImport, `return fmt.Errorf("load thing: %w", err)`, 0},
		{"context after verb", fmtImport, `return fmt.Errorf("%w: thing", err)`, 0},
		{"plain value verb", fmtImport, `return fmt.Errorf("%v", err)`, 0},
		{"two wrap verbs", fmtImport, `return fmt.Errorf("%w%w", a, b)`, 0},
		{"no format args", fmtImport, `return fmt.Errorf("%w")`, 0},
		{"sprintf", fmtImport, `return errors.New(fmt.Sprintf("%w", err))`, 0},
		{"variable format", fmtImport, `return fmt.Errorf(format, err)`, 0},
		{"shadowed fmt", "", `fmt := other{}; return fmt.Errorf("%w", err)`, 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeAt(t, "acme.go", sourceOf(testCase.imports, testCase.body))
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestAnalyzeSkipsFiles(t *testing.T) {
	t.Parallel()

	const source = "package acme\n\nimport \"fmt\"\n\nfunc run() error { return fmt.Errorf(\"%w\", err) }\n"
	testCases := []struct {
		name string
		path string
		want int
	}{
		{"production", "acme.go", 1},
		{"test file", "acme_test.go", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeAt(t, testCase.path, source)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
		})
	}
}

func TestHintNamesRootFix(t *testing.T) {
	t.Parallel()

	got := analyzeAt(t, "acme.go", sourceOf("\t\"fmt\"\n", `return fmt.Errorf("%w", err)`))
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1", len(got))
	}
	want := []string{"wrapcheck", "ignore-sigs", "return"}
	for _, part := range want {
		if !strings.Contains(got[0].Suggestion, part) {
			t.Fatalf("suggestion %q lacks %q", got[0].Suggestion, part)
		}
	}
	if got[0].AnalyzerID != ID {
		t.Fatalf("analyzer = %q", got[0].AnalyzerID)
	}
}
