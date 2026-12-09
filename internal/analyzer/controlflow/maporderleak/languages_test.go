package maporderleak

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestDescribe_Languages(t *testing.T) {
	t.Parallel()

	want := []language.ID{language.Go, language.Python, language.Dart}
	got := slices.Clone(Describe().Languages)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("Languages = %v, want %v", got, want)
	}
}

func TestAnalyze_Python(t *testing.T) {
	t.Parallel()

	const head = "def keys(items: set[str]):\n    out = []\n    for item in items:\n" +
		"        out.append(item)\n"
	testCases := []struct {
		name string
		body string
		want []string
	}{
		{name: "returned unsorted", body: head + "    return out\n", want: []string{"lib/a.py:3"}},
		{name: "sorted in place", body: head + "    out.sort()\n    return out\n"},
		{name: "sorted on return", body: head + "    return sorted(out)\n"},
		{
			name: "list parameter is ordered",
			body: "def keys(items: list[str]):\n    out = []\n    for item in items:\n" +
				"        out.append(item)\n    return out\n",
		},
		{
			name: "dict is insertion ordered",
			body: "def keys(items: dict[str, int]):\n    out = []\n    for item in items:\n" +
				"        out.append(item)\n    return out\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"lib/a.py": testCase.body})
			if got := spotsOf(t, ctx); !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
