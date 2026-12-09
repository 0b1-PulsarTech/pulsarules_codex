package gosyntax

import (
	"context"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

type varFact struct {
	name   string
	line   int
	exempt string
}

type varCase struct {
	name       string
	files      map[string]string
	neighbours map[string]string
	path       string
	want       []varFact
}

func varCases() []varCase {
	return []varCase{
		{
			name: "state and sentinel",
			files: map[string]string{
				"pkg/a.go": "package p\n\nimport \"errors\"\n\nvar cache = map[string]int{}\n\n" +
					"var ErrX = errors.New(\"x\")\n",
			},
			path: "pkg/a.go",
			want: []varFact{{"cache", 5, ""}, {"ErrX", 7, "sentinel"}},
		},
		{
			name: "type declared in a sibling file makes a conversion an assertion",
			files: map[string]string{
				"pkg/a.go": "package p\n\nvar _ I = handler(nil)\n\ntype I interface{}\n",
				"pkg/b.go": "package p\n\ntype handler func()\n",
			},
			path: "pkg/a.go",
			want: []varFact{{"_", 3, "assertion"}},
		},
		{
			name: "var assigned in TestMain of a sibling test",
			files: map[string]string{
				"pkg/a_test.go": "package p\n\nvar dsn string\n",
				"pkg/b_test.go": "package p\n\nfunc TestMain(m *testing.M) { dsn = \"x\" }\n",
			},
			path: "pkg/a_test.go",
			want: []varFact{{"dsn", 3, "reassigned"}},
		},
		{
			name:  "second blank in one spec repeats",
			files: map[string]string{"pkg/a.go": "package p\n\nvar _, _ = f(), g()\n"},
			path:  "pkg/a.go",
			want:  []varFact{{"_", 3, ""}, {"_", 3, "repeat"}},
		},
		{
			name:       "type declared in an unlisted neighbour",
			files:      map[string]string{"pkg/a.go": "package p\n\nvar _ = handler(nil)\n"},
			neighbours: map[string]string{"pkg/b.go": "package p\n\ntype handler func()\n"},
			path:       "pkg/a.go",
			want:       []varFact{{"_", 3, "assertion"}},
		},
		{
			name: "constructor imported from an unlisted package of the module",
			files: map[string]string{
				"pkg/a.go": "package p\n\nimport \"example.com/app/internal/fault\"\n\n" +
					"var ErrX = fault.Transient(\"x\", \"y\")\n\nvar cache = fault.Transient(\"c\", \"d\")\n",
			},
			neighbours: map[string]string{
				"internal/fault/fault.go": "package fault\n\ntype Error struct{}\n\n" +
					"func Transient(key, message string) *Error { return nil }\n",
			},
			path: "pkg/a.go",
			want: []varFact{{"ErrX", 5, "sentinel"}, {"cache", 7, ""}},
		},
		{
			name:  "build-ignored neighbour declares nothing",
			files: map[string]string{"pkg/a.go": "package p\n\nvar _ = handler(nil)\n"},
			neighbours: map[string]string{
				"pkg/b.go": "//go:build ignore\n\npackage p\n\ntype handler func()\n",
			},
			path: "pkg/a.go",
			want: []varFact{{"_", 3, ""}},
		},
	}
}

func summarizeVars(t *testing.T, testCase varCase) *syntax.File {
	t.Helper()

	cache := astcache.New()
	sources := make([]syntax.Source, 0, len(testCase.files))
	for path, body := range testCase.files {
		if _, err := cache.Parse(path, []byte(body)); err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		sources = append(sources, syntax.Source{Path: path, Content: []byte(body)})
	}
	got, err := New(cache).Summarize(context.Background(), syntax.Corpus{
		Sources: sources,
		Module:  func() string { return "example.com/app" },
		Read: func(path string) ([]byte, bool) {
			body, ok := testCase.neighbours[path]
			return []byte(body), ok
		},
		Neighbours: func(string) []string {
			var paths []string
			for path := range testCase.neighbours {
				paths = append(paths, path)
			}
			return paths
		},
	})
	if err != nil {
		t.Fatalf("Summarize: %v", err)
	}
	return got[testCase.path]
}

func TestSummarizeVarDeclarations(t *testing.T) {
	t.Parallel()

	for _, testCase := range varCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := summarizeVars(t, testCase)
			if !file.Caps.Has(syntax.CapDeclarations) {
				t.Fatalf("Caps = %v, want declarations", file.Caps.Names())
			}
			facts := make([]varFact, 0, len(file.Declarations))
			for _, decl := range file.Declarations {
				facts = append(facts, varFact{decl.Name, decl.Line, decl.Exempt})
			}
			if !slices.Equal(facts, testCase.want) {
				t.Fatalf("declarations = %+v, want %+v", facts, testCase.want)
			}
		})
	}
}
