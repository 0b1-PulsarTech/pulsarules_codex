package mirror

import (
	"slices"
	"testing"
)

func TestComponents(t *testing.T) {
	t.Parallel()

	edges := [][2]string{{"a", "b"}, {"c", "d"}, {"b", "e"}, {"f", "g"}}
	testCases := []struct {
		name  string
		merge bool
		want  [][]int
	}{
		{"merged", true, [][]int{{0, 2}, {1}, {3}}},
		{"alone", false, [][]int{{0}, {1}, {2}, {3}}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Components(edges, testCase.merge)
			if !slices.EqualFunc(got, testCase.want, slices.Equal) {
				t.Fatalf("components = %v, want %v", got, testCase.want)
			}
		})
	}
}
