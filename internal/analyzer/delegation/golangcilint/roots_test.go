package golangcilint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/process"
)

func TestParseOutput_ConfigInTools(t *testing.T) {
	t.Parallel()

	const project = "/work/acme"
	testCases := []struct {
		name         string
		config       string
		filename     string
		wantFile     string
		wantSeverity finding.Severity
	}{
		{
			"config in tools climbs back in", "/work/acme/tools/.golangci.yml",
			"../internal/foo.go", "internal/foo.go", finding.SeverityWarning,
		},
		{
			"config in tools names its own dir", "/work/acme/tools/.golangci.yml",
			"cfg/foo.go", "tools/cfg/foo.go", finding.SeverityWarning,
		},
		{
			"config at the root keeps the path", "/work/acme/.golangci.yml",
			"internal/foo.go", "internal/foo.go", finding.SeverityWarning,
		},
		{
			"no config keeps the path", "", "internal/foo.go",
			"internal/foo.go", finding.SeverityWarning,
		},
		{
			"still outside after resolution", "/work/acme/tools/.golangci.yml",
			"../../gone/foo.go", "../../gone/foo.go", finding.SeverityError,
		},
		{
			"absolute inside the project", "/work/acme/tools/.golangci.yml",
			"/work/acme/internal/foo.go", "internal/foo.go", finding.SeverityWarning,
		},
		{
			"absolute outside the project", "/work/acme/tools/.golangci.yml",
			"/opt/acme/foo.go", "/opt/acme/foo.go", finding.SeverityError,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			stdout := `{"Issues":[{"FromLinter":"a","Text":"x",` +
				`"Pos":{"Filename":"` + testCase.filename + `","Line":7}}]}`
			roots := newLintRoots(
				lintTarget{project: project, module: project}, testCase.config,
			)
			got := NewAnalyzer(
				"",
				withoutVXC(),
			).parseOutput(process.Result{Stdout: stdout}, nil, roots)
			if len(got) != 1 {
				t.Fatalf("got %d findings, want 1: %+v", len(got), got)
			}
			if got[0].File != testCase.wantFile || got[0].Severity != testCase.wantSeverity {
				t.Fatalf("got %s %v, want %s %v",
					got[0].File, got[0].Severity, testCase.wantFile, testCase.wantSeverity)
			}
		})
	}
}

func TestLintRoots_place(t *testing.T) {
	t.Parallel()

	project := packageWorkspace(t, "")
	module := filepath.Join(project, "mod")
	testCases := []struct {
		name     string
		filename string
		changed  []string
		want     string
	}{
		{name: "relative to the config dir", filename: "../pkg/acme.go", want: "pkg/acme.go"},
		{name: "relative to the project", filename: "pkg/acme.go", want: "pkg/acme.go"},
		{name: "relative to the module", filename: "inner/inner.go", want: "mod/inner/inner.go"},
		{
			name:     "a file nowhere keeps the first reading",
			filename: "gone.go",
			want:     "tools/gone.go",
		},
		{
			name: "a changed package wins over a namesake", filename: "go.mod",
			changed: []string{"mod"}, want: "mod/go.mod",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			target := lintTarget{project: project, module: module, changed: testCase.changed}
			roots := newLintRoots(target, filepath.Join(project, "tools", ".golangci.yml"))
			if got, inside := roots.place(testCase.filename); !inside || got != testCase.want {
				t.Fatalf("place() = %q (%v), want %q", got, inside, testCase.want)
			}
		})
	}
}

func TestResolvedConfigFlag(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		files      []string
		configPath string
		want       string
	}{
		{
			name:       "explicit absolute path",
			configPath: "/explicit/.golangci.yml",
			want:       "/explicit/.golangci.yml",
		},
		{
			name:       "explicit relative path joins the project",
			configPath: "build/lint.yml",
			want:       "build/lint.yml",
		},
		{name: "root yml", files: []string{".golangci.yml"}, want: ".golangci.yml"},
		{name: "root yaml", files: []string{".golangci.yaml"}, want: ".golangci.yaml"},
		{name: "root toml", files: []string{".golangci.toml"}, want: ".golangci.toml"},
		{name: "root json", files: []string{".golangci.json"}, want: ".golangci.json"},
		{
			name:  "yml wins over yaml",
			files: []string{".golangci.yaml", ".golangci.yml"},
			want:  ".golangci.yml",
		},
		{
			name:  "tools directory",
			files: []string{"tools/.golangci.yaml"},
			want:  "tools/.golangci.yaml",
		},
		{
			name:  "build directory",
			files: []string{"build/.golangci.yml"},
			want:  "build/.golangci.yml",
		},
		{name: "nothing found"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for _, name := range testCase.files {
				path := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte("linters:\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			want := testCase.want
			if want != "" && !filepath.IsAbs(want) {
				want = filepath.Join(dir, want)
			}
			if got := ConfigPath(dir, testCase.configPath); got != want {
				t.Fatalf("ConfigPath = %q, want %q", got, want)
			}
		})
	}
}
