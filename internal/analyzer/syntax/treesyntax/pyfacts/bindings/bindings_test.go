package bindings

import (
	"slices"
	"strings"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source []string
		want   []syntax.Binding
	}{
		{
			name:   "tuple target",
			source: []string{"one, two = pair"},
			want:   []syntax.Binding{{Name: "one"}, {Name: "two"}},
		},
		{
			name:   "with and walrus",
			source: []string{"with opener() as one:", "    pass", "(two := pick())"},
			want:   []syntax.Binding{{Name: "one"}, {Name: "two"}},
		},
		{
			name:   "attribute of self",
			source: []string{"self.save = sync"},
			want:   []syntax.Binding{{Name: "save", Member: true}},
		},
		{name: "attribute of another object", source: []string{"repo.save = sync"}},
		{
			name:   "class body",
			source: []string{"class Repo:", "    save = sync(save)"},
			want:   []syntax.Binding{{Name: "save", Member: true}, {Name: "save"}},
		},
		{
			name:   "two imports of one name",
			source: []string{"from one import save", "from two import save"},
			want:   []syntax.Binding{{Name: "save"}},
		},
		{
			name:   "dotted imports of one package",
			source: []string{"import app.one", "import app.two"},
		},
		{
			name:   "def rivals an import",
			source: []string{"def save():", "    pass", "import app.slow as save"},
			want:   []syntax.Binding{{Name: "save"}},
		},
		{
			name:   "methods of a decorated class",
			source: []string{"@wrap", "class Repo:", "    def save(self):", "        pass"},
			want:   []syntax.Binding{{Name: "save", Member: true}},
		},
		{
			name:   "wildcard after a def",
			source: []string{"def save():", "    pass", "from slow import *"},
			want:   []syntax.Binding{{Name: "save"}},
		},
		{
			name:   "wildcard before a def",
			source: []string{"from slow import *", "def save():", "    pass"},
		},
		{
			name: "method does not rival an import",
			source: []string{
				"from repo import save", "class Repo:", "    def save(self):", "        pass",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			source := []byte(strings.Join(testCase.source, "\n") + "\n")
			lang := python.Language()
			tree, err := ts.NewParser(lang).ParseStrict(source)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}
			defer tree.Release()

			got := Collect(tree.RootNode(), lang, source)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("bindings = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
