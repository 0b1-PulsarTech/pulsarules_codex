package namechain

import (
	"slices"
	"testing"

	ts "github.com/odvcencio/gotreesitter"
	"github.com/odvcencio/gotreesitter/grammars/python"
)

func chainOf(t *testing.T, source string) ([]string, bool) {
	t.Helper()

	text := []byte(source + "\n")
	lang := python.Language()
	tree, err := ts.NewParser(lang).ParseStrict(text)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	defer tree.Release()
	node := tree.RootNode()
	if node.Type(lang) == "module" {
		node = node.NamedChild(0)
	}
	if node.Type(lang) == "expression_statement" {
		node = node.NamedChild(0)
	}
	return Of(node, lang, text)
}

func TestOf(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []string
		wantOK bool
	}{
		{name: "name", source: "user", want: []string{"user"}, wantOK: true},
		{name: "two levels", source: "user.id", want: []string{"user", "id"}, wantOK: true},
		{
			name: "three levels", source: "user.profile.id",
			want: []string{"user", "profile", "id"}, wantOK: true,
		},
		{name: "call", source: "user.name()"},
		{name: "index", source: "row[0]"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, ok := chainOf(t, testCase.source)
			if ok != testCase.wantOK || !slices.Equal(got, testCase.want) {
				t.Fatalf("Of() = %v, %v; want %v, %v", got, ok, testCase.want, testCase.wantOK)
			}
		})
	}
}
