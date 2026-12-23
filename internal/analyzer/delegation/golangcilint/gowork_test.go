package golangcilint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestParseGoWorkModules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		content string
		write   bool
		want    []string
	}{
		{
			name:    "single lines",
			content: "go 1.22.0\n\nuse ./internal/foo\n\nuse ./cmd/bar\n\nreplace example.com/old => ../local/new\n",
			write:   true,
			want:    []string{"./internal/foo", "./cmd/bar"},
		},
		{
			name:    "block",
			content: "go 1.22.0\n\nuse (\n\t./a // first\n\t\"./b\"\n)\n",
			write:   true,
			want:    []string{"./a", "./b"},
		},
		{name: "missing file"},
		{name: "malformed falls back to nil", content: "bogus directive\n", write: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if testCase.write {
				path := filepath.Join(dir, "go.work")
				if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := parseGoWorkModules(dir); !slices.Equal(got, testCase.want) {
				t.Fatalf("parseGoWorkModules() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestSelectedLintModules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		selected []string
		want     []string
	}{
		{
			name:     "selection retains matching workspace modules",
			selected: []string{"b", "c"}, want: []string{"./b", "./c"},
		},
		{name: "empty selection keeps all modules", want: []string{"./a", "./b", "./c"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := []string{"./a", "./b", "./c"}
			got = selectedLintModules(got, testCase.selected)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("selectedLintModules = %v, want %v", got, testCase.want)
			}
		})
	}
}

func packageWorkspace(t *testing.T, workspace string) string {
	t.Helper()

	project := t.TempDir()
	files := map[string]string{
		"go.mod": "module acme\n", "root.go": "", "pkg/acme.go": "", "pkg/sub/sub.go": "",
		"mod/go.mod": "module acme/mod\n", "mod/mod.go": "", "mod/inner/inner.go": "",
		"pkg/testdata/case.go": "",
	}
	if workspace != "" {
		files["go.work"] = workspace
	}
	for name, content := range files {
		target := filepath.Join(project, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func TestPackageTargets(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		workspace string
		changed   []string
		want      []string
	}{
		{
			name:    "a file selects its package once",
			changed: []string{"pkg/acme.go", "pkg/acme_test.go"}, want: []string{".: pkg"},
		},
		{name: "a root file selects the root package", changed: []string{"root.go"}, want: []string{
			".: .",
		}},
		{name: "a deleted package has nothing to lint", changed: []string{"gone/gone.go"}},
		{name: "testdata and other languages are not packages", changed: []string{
			"pkg/testdata/case.go", "pkg/readme.md",
		}},
		{
			name:    "a nested module outside a workspace stays out, as in the full gate",
			changed: []string{"mod/mod.go"},
		},
		{
			name:      "each package goes to its deepest workspace module",
			workspace: "go 1.27\n\nuse (\n .\n ./mod\n)\n",
			changed:   []string{"mod/inner/inner.go", "pkg/sub/sub.go", "mod/mod.go"},
			want:      []string{".: pkg/sub", "mod: mod mod/inner"},
		},
		{
			name:      "a module the workspace does not list stays out",
			workspace: "go 1.27\n\nuse ./mod\n",
			changed:   []string{"pkg/acme.go", "mod/mod.go"}, want: []string{"mod: mod"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			project := packageWorkspace(t, testCase.workspace)
			ctx := &pass.Context{ProjectDir: project}
			for _, name := range testCase.changed {
				ctx.ChangedFiles = append(
					ctx.ChangedFiles, pass.FileChange{Path: name, Extension: filepath.Ext(name)},
				)
			}

			var got []string
			for _, target := range packageTargets(project, changedPackages(ctx)) {
				module, err := filepath.Rel(project, target.module)
				if err != nil {
					t.Fatal(err)
				}
				got = append(got, module+": "+strings.Join(target.packages, " "))
			}
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("targets = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestLintTarget_keep(t *testing.T) {
	t.Parallel()

	target := lintTarget{packages: []string{"pkg"}}
	inside := delegated("errcheck", "pkg/acme.go", 1, "m")
	fileless := delegated("errcheck", "", 0, "m")
	below := delegated("errcheck", "pkg/sub/sub.go", 1, "m")

	got := target.keep([]finding.Finding{inside, below, fileless})

	if want := []finding.Finding{inside, fileless}; !slices.Equal(got, want) {
		t.Fatalf("keep() = %+v, want %+v", got, want)
	}
}
