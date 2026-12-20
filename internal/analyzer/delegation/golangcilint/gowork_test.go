package golangcilint

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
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
			if got := resolvedConfigFlag(dir, testCase.configPath); got != want {
				t.Fatalf("resolvedConfigFlag = %q, want %q", got, want)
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
