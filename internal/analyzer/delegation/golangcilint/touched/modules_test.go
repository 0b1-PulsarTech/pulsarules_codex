package touched

import (
	"os"
	"path/filepath"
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

func TestWorkspace_Isolates(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		workspace Workspace
		module    string
		want      bool
	}{
		{name: "the root without any go.work", module: "."},
		{name: "a nested module without any go.work", module: "tools", want: true},
		{
			name:      "a nested module a go.work above lists",
			workspace: Workspace{Above: []string{".", "tools"}}, module: "tools",
		},
		{
			name:      "a module the project go.work leaves out",
			workspace: Workspace{Uses: []string{"./tools"}}, module: ".", want: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.workspace.Isolates(testCase.module); got != testCase.want {
				t.Fatalf("Isolates(%q) = %v, want %v", testCase.module, got, testCase.want)
			}
		})
	}
}

func TestListedBy(t *testing.T) {
	t.Parallel()

	parent := t.TempDir()
	work := filepath.Join(parent, "go.work")
	content := "go 1.27\n\nuse (\n\t./app\n\t./app/tools\n\t./lib\n)\n"
	if err := os.WriteFile(work, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	testCases := []struct {
		name string
		work string
		want []string
	}{
		{
			name: "uses are read relative to the project", work: work,
			want: []string{".", "tools", "../lib"},
		},
		{name: "go.work switched off", work: "off"},
		{name: "no go.work"},
		{name: "a go.work that is gone", work: filepath.Join(parent, "none", "go.work")},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := ListedBy(filepath.Join(parent, "app"), testCase.work)

			if !slices.Equal(got, testCase.want) {
				t.Fatalf("ListedBy(%q) = %q, want %q", testCase.work, got, testCase.want)
			}
		})
	}
}
