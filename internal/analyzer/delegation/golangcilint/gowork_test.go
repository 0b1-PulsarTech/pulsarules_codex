package golangcilint

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/touched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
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

	got := packageTargets("/work", touched.Selection{
		Changed: []string{"one/acme"},
		Modules: []touched.Module{
			{Dir: "one", Packages: []string{"one/acme", "one/use"}},
			{Dir: "tools", Packages: []string{"tools/gen"}, IsIsolated: true},
			{Dir: "two", Packages: []string{"two/use"}, IsWhole: true},
		},
	})

	calls := make([]string, 0, len(got))
	for _, target := range got {
		call := vxcRunner{}.invocation(target, "")
		calls = append(calls, strings.Join(slices.Concat(
			[]string{call.dir}, call.env, call.args[len(call.args)-max(1, len(target.packages)):],
		), " "))
	}
	want := []string{
		"/work/one ./acme ./use", "/work/tools GOWORK=off ./gen", "/work/two ./...",
	}
	if !slices.Equal(calls, want) {
		t.Fatalf("calls = %q, want %q", calls, want)
	}
}

func TestLintTarget_keep(t *testing.T) {
	t.Parallel()

	target := lintTarget{project: packageWorkspace(t, ""), changed: []string{"pkg"}}
	inside := delegated("errcheck", "pkg/acme.go", 1, "m")
	fileless := delegated("errcheck", "", 0, "m")
	below := delegated("errcheck", "pkg/sub/sub.go", 1, "m")
	misplaced := delegated("errcheck", "tools/pkg/acme.go", 1, "m")
	broken := delegated("typecheck", "pkg/sub/sub.go", 1, "m")
	broken.IsBuildError = true

	got := target.keep([]finding.Finding{inside, below, fileless, misplaced, broken})

	if want := []finding.Finding{inside, fileless, misplaced, broken}; !slices.Equal(got, want) {
		t.Fatalf("keep() = %+v, want %+v", got, want)
	}
}
