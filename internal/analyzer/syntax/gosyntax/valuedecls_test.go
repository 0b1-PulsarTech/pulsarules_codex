package gosyntax

import (
	"slices"
	"strings"
	"testing"
)

type valueFact struct {
	name, kind, typeName, init string
	line                       int
	owners                     string
}

func TestSummarizeValueDeclarations(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		files      map[string]string
		neighbours map[string]string
		want       []valueFact
	}{
		{
			name: "const and var carry kind, init, type and the sole owner",
			files: map[string]string{
				"pkg/a.go": "package p\n\nconst limit int = 3\n\nvar base = 1\n\n" +
					"func Run() int { return limit + base }\n",
			},
			want: []valueFact{
				{"limit", "const", "int", "literal", 3, "Run"},
				{"base", "var", "", "literal", 5, "Run"},
			},
		},
		{
			name: "two functions give two owners and a package-level use gives an empty owner",
			files: map[string]string{
				"pkg/a.go": "package p\n\nconst shared = 1\n\nconst derived = shared + 1\n\n" +
					"func A() int { return shared }\n\nfunc B() int { return derived }\n\n" +
					"func C() int { return derived }\n",
			},
			want: []valueFact{
				{"shared", "const", "", "literal", 3, ""},
				{"derived", "const", "", "literal", 5, "B|C"},
			},
		},
		{
			name: "a closure is its own owner and an initializer call is a call",
			files: map[string]string{
				"pkg/a.go": "package p\n\nvar pat = compile()\n\nvar items = []int{1}\n\n" +
					"func Run() { _ = func() { _ = pat }; _ = items }\n",
			},
			want: []valueFact{
				{"pat", "var", "", "call", 3, "the enclosing closure"},
				{"items", "var", "", "composite", 5, "Run"},
			},
		},
		{
			name:  "a use in an untouched sibling counts",
			files: map[string]string{"pkg/a.go": "package p\n\nvar counter = 0\n"},
			neighbours: map[string]string{
				"pkg/b.go": "package p\n\nfunc Track() { counter++ }\n",
			},
			want: []valueFact{{"counter", "var", "", "literal", 3, "Track"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := summarizeVars(t, varCase{
				files: testCase.files, neighbours: testCase.neighbours, path: "pkg/a.go",
			})
			got := make([]valueFact, 0, len(file.Declarations))
			for _, decl := range file.Declarations {
				got = append(got, valueFact{
					decl.Name, decl.Kind, decl.Type, decl.Init, decl.Line,
					strings.Join(decl.Owners, "|"),
				})
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("declarations = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
