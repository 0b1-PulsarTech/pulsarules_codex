package httptimeout

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/testfile"
)

func contextOf(t *testing.T, contents map[string]string) *pass.Context {
	t.Helper()
	classifier := testfile.Defaults()
	goCache := astcache.New()
	sources := make([]syntax.Source, 0, len(contents))
	changed := make([]pass.FileChange, 0, len(contents))
	for path, content := range contents {
		isTest := classifier.IsTest(path)
		if filepath.Ext(path) == ".go" {
			if _, err := goCache.Parse(path, []byte(content)); err != nil {
				t.Fatalf("parse %s: %v", path, err)
			}
		}
		sources = append(
			sources,
			syntax.Source{Path: path, IsTest: isTest, Content: []byte(content)},
		)
		changed = append(changed, pass.FileChange{
			Path: path, Extension: filepath.Ext(path), IsTest: isTest,
		})
	}
	cache := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(goCache), tssyntax.New(), treesyntax.New()},
		syntax.Corpus{
			Sources: sources,
			Read: func(path string) ([]byte, bool) {
				content, ok := contents[path]
				return []byte(content), ok
			},
			Module: func() string { return "" },
		},
	)
	return &pass.Context{Syntax: cache, ChangedFiles: changed}
}

func spots(t *testing.T, contents map[string]string) []string {
	t.Helper()
	return langfixture.Spots(NewAnalyzer().Analyze(contextOf(t, contents)))
}

func TestAnalyzeGo(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   []string
	}{
		{
			name: "literal without a timeout", path: "a.go",
			source: "package p\n\nimport \"net/http\"\n\nvar c = http.Client{}\n",
			want:   []string{"a.go:5"},
		},
		{
			name:   "pointer literal with other fields",
			path:   "a.go",
			source: "package p\n\nimport \"net/http\"\n\nfunc f() { _ = &http.Client{Transport: nil} }\n",
			want:   []string{"a.go:5"},
		},
		{
			name: "literal with a timeout", path: "a.go",
			source: "package p\n\nimport \"net/http\"\n\nvar c = http.Client{Timeout: 3}\n",
		},
		{
			name: "unkeyed literal is unknown", path: "a.go",
			source: "package p\n\nimport \"net/http\"\n\nvar c = http.Client{nil, nil, nil, 0}\n",
		},
		{
			name: "default client as receiver, value and argument", path: "a.go",
			source: "package p\n\nimport \"net/http\"\n\nfunc f(r *http.Request) {\n" +
				"\thttp.DefaultClient.Do(r)\n\tc := http.DefaultClient\n\tuse(http.DefaultClient)\n\t_ = c\n}\n",
			want: []string{"a.go:6", "a.go:7", "a.go:8"},
		},
		{
			name: "package level helpers", path: "a.go",
			source: "package p\n\nimport \"net/http\"\n\nfunc f() {\n\thttp.Get(\"u\")\n" +
				"\thttp.Post(\"u\", \"t\", nil)\n\thttp.Head(\"u\")\n\thttp.PostForm(\"u\", nil)\n" +
				"\thttp.NewRequest(\"GET\", \"u\", nil)\n}\n",
			want: []string{"a.go:6", "a.go:7", "a.go:8", "a.go:9"},
		},
		{
			name: "aliased import is resolved", path: "a.go",
			source: "package p\n\nimport h \"net/http\"\n\nvar c = h.Client{}\nvar d = h.Get\n",
			want:   []string{"a.go:5"},
		},
		{
			name: "same names from another package", path: "a.go",
			source: "package p\n\nimport http \"example.test/http\"\n\nvar c = http.Client{}\n" +
				"func f() { http.Get(\"u\") }\n",
		},
		{
			name: "tests tree helper is excluded", path: "tests/internal/test/client.go",
			source: "package p\n\nimport \"net/http\"\n\nvar c = http.Client{}\n",
		},
		{
			name: "test file is excluded", path: "a_test.go",
			source: "package p\n\nimport \"net/http\"\n\nvar c = http.Client{}\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := spots(t, map[string]string{testCase.path: testCase.source})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeGoMarkers(t *testing.T) {
	t.Parallel()

	const head = "package p\n\nimport \"net/http\"\n\n"
	testCases := []struct {
		name   string
		source string
		want   []string
	}{
		{
			name:   "marker above with a reason",
			source: head + "// pulsarules:streaming sse feed has no total deadline\nvar c = http.Client{}\n",
		},
		{
			name:   "trailing marker with a reason",
			source: head + "var c = http.Client{} // pulsarules:streaming connect stream\n",
		},
		{
			name:   "marker without a reason allows nothing",
			source: head + "// pulsarules:streaming\nvar c = http.Client{}\n",
			want:   []string{"a.go:5"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := spots(t, map[string]string{"a.go": testCase.source})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	type identity struct{ id, rule, severity string }
	described := Describe()
	got := identity{described.ID, described.Rule, described.Severity}
	if want := (identity{ID, "http-clients", "warning"}); got != want {
		t.Fatalf("descriptor = %+v, want %+v", got, want)
	}
}
