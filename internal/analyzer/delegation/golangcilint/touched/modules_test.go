package touched

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestModuleDirs(t *testing.T) {
	t.Parallel()

	tree := fstest.MapFS{}
	for _, name := range []string{
		"tools/go.mod", "go.mod", "a/b/go.mod", "vendor/c/go.mod", "testdata/d/go.mod",
		"node_modules/e/go.mod", ".hidden/f/go.mod", "_old/g/go.mod", "h/go.sum",
	} {
		tree[name] = &fstest.MapFile{}
	}
	skips := source.NewSkipSet(source.DefaultSkipDirs())

	got := ModuleDirs(source.NewFSProvider(tree, "", skips))

	if want := []string{".", "a/b", "tools"}; !slices.Equal(got, want) {
		t.Fatalf("ModuleDirs() = %q, want %q", got, want)
	}
}

func TestWorkspace_Lists(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		uses   []string
		module string
		want   bool
	}{
		{name: "the root without a go.work", module: ".", want: true},
		{name: "a nested module without a go.work", module: "tools"},
		{name: "a used module", uses: []string{"./tools"}, module: "tools", want: true},
		{name: "a root the go.work leaves out", uses: []string{"./tools"}, module: "."},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Workspace{Uses: testCase.uses}.Lists(testCase.module)

			if got != testCase.want {
				t.Fatalf("Lists(%q) = %v, want %v", testCase.module, got, testCase.want)
			}
		})
	}
}
