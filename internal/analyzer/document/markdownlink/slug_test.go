package markdownlink

import (
	"slices"
	"testing"
)

func TestSlugsOf(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		title string
		want  []string
	}{
		{"What's `go vet`, A/B?", []string{"whats-go-vet-ab"}},
		{"The `Map<Key>` type", []string{"the-mapkey-type"}},
		{"Uses <b>bold</b>", []string{"uses-bboldb", "uses-bold"}},
		{"See <https://example.test/a>", []string{"see-httpsexampletesta"}},
		{"_private and snake_case", []string{"_private-and-snake_case", "private-and-snake_case"}},
		{"A < B", []string{"a--b"}},
		{"[one][two] and [three](four.md)", []string{"one-and-three", "onetwo-and-three"}},
		{"Index grid[0][1]", []string{"index-grid0", "index-grid01"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.title, func(t *testing.T) {
			t.Parallel()

			if got := slugsOf(testCase.title); !slices.Equal(got, testCase.want) {
				t.Errorf("slugsOf() = %q, want %q", got, testCase.want)
			}
		})
	}
}
