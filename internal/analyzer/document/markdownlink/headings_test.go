package markdownlink

import (
	"maps"
	"slices"
	"testing"
)

func TestAnchorsIn(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		src  string
		want []string
	}{
		{"punctuation and case", "## What's `go vet`, A/B? ##\n", []string{"whats-go-vet-ab"}},
		{"a repeated title is numbered", "# A\n# A\n# A\n", []string{"a", "a-1", "a-2"}},
		{
			"an underlined title",
			"Big Title\n=========\n\nSmall\n---\n",
			[]string{"big-title", "small"},
		},
		{"a rule is no title", "text\n\n---\n", nil},
		{"a linked title", "### [The gate](gate.md) step\n", []string{"the-gate-step"}},
		{
			"an explicit anchor",
			"<a id=\"Old-Name\"></a> <a name=\"two\">\n",
			[]string{"old-name", "two"},
		},
		{
			"accents and underscores stay",
			"# Caf\u00e9 snake_case\n",
			[]string{"caf\u00e9-snake_case"},
		},
		{
			"an anchor inside the title",
			"## <a name=\"x1\"></a>Install\n",
			[]string{"a-namex1ainstall", "install", "x1"},
		},
		{
			"an anchor in single quotes or none",
			"<a id='single'></a><a\nname=bare></a>\n",
			[]string{"bare", "single"},
		},
		{
			"emphasis",
			"## _Note_ on `__init__`\n",
			[]string{"_note_-on-__init__", "note-on-__init__"},
		},
		{"a quoted title", "> > ## Quoted\n", []string{"quoted"}},
		{"a custom id", "## Setup {#Custom}\n", []string{"custom", "setup", "setup-custom"}},
		{"a reference link", "## See [ref][r] too\n", []string{"see-ref-too", "see-refr-too"}},
		{"a commented title", "<!--\n# Gone\n-->\n# Here\n", []string{"here"}},
		{"code is no title", "```sh\n# not a title\n```\n#nospace\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := slices.Sorted(maps.Keys(anchorsIn(testCase.src)))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("anchorsIn() = %q, want %q", got, testCase.want)
			}
		})
	}
}
