package pass

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestResolveModulePath(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		goModBody  string
		writeGoMod bool
		want       string
		wantErr    error
	}{
		{
			name:       "simple module directive",
			writeGoMod: true,
			goModBody:  "module example.com/target\n\ngo 1.24\n",
			want:       "example.com/target",
		},
		{
			name:       "module directive not on first line",
			writeGoMod: true,
			goModBody:  "// a leading comment\nmodule example.com/other\n",
			want:       "example.com/other",
		},
		{
			name:       "syntax error elsewhere keeps the path",
			writeGoMod: true,
			goModBody:  "module example.com/x\n\nrequire (\n",
			want:       "example.com/x",
		},
		{
			name:       "bare module line",
			writeGoMod: true,
			goModBody:  "module\n",
			wantErr:    ErrNoModuleDirective,
		},
		{
			name:       "missing go.mod",
			writeGoMod: false,
			wantErr:    os.ErrNotExist,
		},
		{
			name:       "go.mod with no module directive",
			writeGoMod: true,
			goModBody:  "go 1.24\n",
			wantErr:    ErrNoModuleDirective,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			projectDir := t.TempDir()
			if testCase.writeGoMod {
				if err := os.WriteFile(
					filepath.Join(projectDir, "go.mod"),
					[]byte(testCase.goModBody),
					0o644,
				); err != nil {
					t.Fatal(err)
				}
			}

			got, err := ModulePath(projectDir)
			if testCase.wantErr != nil {
				if !errors.Is(err, testCase.wantErr) {
					t.Fatalf("err = %v, want wrapping %v", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != testCase.want {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestModuleScope(t *testing.T) {
	t.Parallel()

	scope := ModuleScope{Selected: []string{"apps/x"}, Others: []string{"apps/x/sub", "apps/y"}}
	testCases := []struct {
		name  string
		scope ModuleScope
		path  string
		want  [2]bool
	}{
		{name: "no selection owns everything", path: "apps/y/a.go", want: [2]bool{true, false}},
		{
			name:  "selected module file",
			scope: scope,
			path:  "apps/x/a.go",
			want:  [2]bool{true, false},
		},
		{
			name:  "selected module dir itself",
			scope: scope,
			path:  "apps/x",
			want:  [2]bool{true, false},
		},
		{
			name:  "nested unselected module",
			scope: scope,
			path:  "apps/x/sub/a.go",
			want:  [2]bool{false, true},
		},
		{name: "sibling module", scope: scope, path: "apps/y/a.go", want: [2]bool{false, true}},
		{
			name:  "name prefix is not containment",
			scope: scope,
			path:  "apps/xy/a.go",
			want:  [2]bool{false, false},
		},
		{name: "root file", scope: scope, path: "go.work", want: [2]bool{false, false}},
		{
			name:  "root module claims root files",
			scope: ModuleScope{Selected: []string{"apps/x"}, Others: []string{"."}},
			path:  "main.go", want: [2]bool{false, true},
		},
		{
			name:  "root module yields to the selected module",
			scope: ModuleScope{Selected: []string{"apps/x"}, Others: []string{"."}},
			path:  "apps/x/a.go", want: [2]bool{true, false},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := [2]bool{
				testCase.scope.Owns(testCase.path),
				testCase.scope.Excludes(testCase.path),
			}
			if got != testCase.want {
				t.Errorf("Owns, Excludes = %+v, want %+v", got, testCase.want)
			}
		})
	}
}
