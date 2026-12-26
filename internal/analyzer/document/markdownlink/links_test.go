package markdownlink

import (
	"slices"
	"testing"
)

func TestLinksIn(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		src  string
		want []link
	}{
		{
			"inline and image",
			"see [a](a.md) and ![b](img/b.png)\n",
			[]link{{1, "a.md"}, {1, "img/b.png"}},
		},
		{"a title and spaces", "\n[a]( a.md \"Title\" )\n", []link{{2, "a.md"}}},
		{"angle brackets", "[a](<a b.md>)\n", []link{{1, "a b.md"}}},
		{"balanced parentheses", "[a](a_(b).md)\n", []link{{1, "a_(b).md"}}},
		{"a definition", "[ref]: ../x.md \"T\"\n", []link{{1, "../x.md"}}},
		{"a footnote is no link", "[^1]: a note.md\n", nil},
		{"an open parenthesis is no link", "[a](a.md\n", nil},
		{
			"a comment is skipped",
			"<!-- [a](a.md)\n[b](b.md) --> [c](c.md)\n[d](d.md)\n",
			[]link{{2, "c.md"}, {3, "d.md"}},
		},
		{"code is skipped", "`[a](a.md)`\n\n```go\nBind[T](reg)\n[x]: y\n```\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := linksIn(testCase.src); !slices.Equal(got, testCase.want) {
				t.Errorf("linksIn() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestLocal(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		target string
		want   destinationParts
		isIn   bool
	}{
		{"a.md#top", destinationParts{"a.md", "top"}, true},
		{"a%20b.md", destinationParts{"a b.md", ""}, true},
		{"#top", destinationParts{"", "top"}, true},
		{"https://example.test/a.md", destinationParts{}, false},
		{"mailto:dev@example.test", destinationParts{}, false},
		{"//example.test/a", destinationParts{}, false},
		{"/a.md", destinationParts{}, false},
		{"{{ .URL }}", destinationParts{}, false},
		{"%zz", destinationParts{}, false},
		{"", destinationParts{}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.target, func(t *testing.T) {
			t.Parallel()

			got, isIn := local(testCase.target)
			if got != testCase.want || isIn != testCase.isIn {
				t.Errorf("local() = %+v, %v, want %+v, %v", got, isIn, testCase.want, testCase.isIn)
			}
		})
	}
}
