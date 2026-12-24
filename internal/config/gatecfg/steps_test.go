package gatecfg

import (
	"fmt"
	"slices"
	"testing"
)

func stepRows(steps Steps) []string {
	rows := make([]string, 0, len(steps))
	for _, step := range steps {
		rows = append(rows, fmt.Sprintf(
			"%s %q %q %q %s", step.ID, step.Kind, step.Run, step.Args, step.Layer,
		))
	}
	return rows
}

func TestSteps_Overlaid(t *testing.T) {
	t.Parallel()
	declare := func(id string, layer Layer, run ...string) Step {
		return Step{ID: id, Kind: "test", Run: run, Layer: layer}
	}
	adjust := func(id string, layer Layer, args ...string) Step {
		return Step{ID: id, Args: args, Layer: layer}
	}
	testCases := []struct {
		name        string
		base, above Steps
		want        []string
	}{
		{
			name:  "a new id is appended",
			base:  Steps{declare("a", LayerUser, "x")},
			above: Steps{declare("b", LayerPrivate, "y")},
			want:  []string{`a "test" ["x"] [] user`, `b "test" ["y"] [] private`},
		},
		{
			name:  "a step with a kind replaces the whole step in place",
			base:  Steps{declare("a", LayerUser, "x"), declare("b", LayerUser, "y")},
			above: Steps{declare("a", LayerPrivate, "z")},
			want:  []string{`a "test" ["z"] [] private`, `b "test" ["y"] [] user`},
		},
		{
			name:  "a step without a kind is kept beside the one it adjusts",
			base:  Steps{declare("a", LayerUser, "x")},
			above: Steps{adjust("a", LayerPrivate, "-v")},
			want:  []string{`a "test" ["x"] [] user`, `a "" [] ["-v"] private`},
		},
		{
			name:  "adjustments of both layers stay in order",
			base:  Steps{adjust("a", LayerUser, "-v")},
			above: Steps{adjust("a", LayerPrivate, "-x")},
			want:  []string{`a "" [] ["-v"] user`, `a "" [] ["-x"] private`},
		},
		{
			name: "a replacement drops what lower layers adjusted, rooted or not",
			base: Steps{
				adjust("a", LayerUser, "-v"), adjust("a@dir", LayerUser, "-x"),
				adjust("ab", LayerUser, "-y"),
			},
			above: Steps{declare("a", LayerPrivate, "z")},
			want:  []string{`ab "" [] ["-y"] user`, `a "test" ["z"] [] private`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := stepRows(testCase.base.Overlaid(testCase.above))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Overlaid() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestSteps_Split(t *testing.T) {
	t.Parallel()
	steps := Steps{{ID: "a", Kind: "test"}, {ID: "a"}, {ID: "b", Kind: "lint"}, {ID: "c"}}

	declared, adjustments := steps.Split()

	got := [2][]string{stepRows(declared), stepRows(adjustments)}
	want := [2][]string{
		{`a "test" [] [] `, `b "lint" [] [] `},
		{`a "" [] [] `, `c "" [] [] `},
	}
	if !slices.Equal(got[0], want[0]) || !slices.Equal(got[1], want[1]) {
		t.Errorf("Split() = %q, want %q", got, want)
	}
}
