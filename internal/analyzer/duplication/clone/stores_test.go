package clone

import (
	"slices"
	"testing"
)

func TestAnalyze_SvelteStores(t *testing.T) {
	t.Parallel()

	const (
		store = "  function bump(step, extra) { $count = $count + step * 2 + extra; }\n"
		state = "  function build(rows, extra) {\n    let total = $state(rows.length + extra * 2);\n" +
			"    return () => total + extra;\n  }\n"
	)
	testCases := []struct {
		name        string
		left, right string
		want        []string
	}{
		{
			name:  "store declared in the component",
			left:  "  const count = writable(0);\n" + store,
			right: "  const count = writable(9);\n" + store,
		},
		{
			name:  "store imported from different modules",
			left:  "  import { count } from 'pkg-aa';\n" + store,
			right: "  import { count } from 'pkg-bb';\n" + store,
		},
		{
			name:  "store imported from one module",
			left:  "  import { count } from 'pkg';\n" + store,
			right: "  import { count } from 'pkg';\n" + store,
			want:  []string{"src/a.svelte:3", "src/b.svelte:3"},
		},
		{
			name:  "rune is not a store",
			left:  "  const state = 1;\n" + state,
			right: "  const state = 2;\n" + state,
			want:  []string{"src/a.svelte:3", "src/b.svelte:3"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsFor(t, fixtureScript, map[string]string{
				"src/a.svelte": svelteScript(testCase.left),
				"src/b.svelte": svelteScript(testCase.right),
			})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
