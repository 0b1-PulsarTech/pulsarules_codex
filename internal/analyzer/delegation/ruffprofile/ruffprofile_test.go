package ruffprofile

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestArgs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{"no config", map[string]string{"app/a.py": ""}, true},
		{
			"pyproject without a ruff table",
			map[string]string{"pyproject.toml": "[project]\nname = 'a'\n"},
			true,
		},
		{
			"pyproject with a ruff table",
			map[string]string{"pyproject.toml": "[tool.ruff.lint]\nignore = ['S113']\n"},
			false,
		},
		{"nested ruff file", map[string]string{"svc/ruff.toml": ""}, false},
		{"hidden ruff file", map[string]string{".ruff.toml": ""}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			for file, text := range testCase.files {
				full := filepath.Join(root, file)
				if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(text), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got := Args(root, maps.Keys(testCase.files))
			isProfiled := slices.ContainsFunc(got, func(arg string) bool {
				return strings.HasPrefix(arg, "--extend-select=")
			})
			if isProfiled != testCase.want {
				t.Fatalf("Args() = %q, want profile %v", got, testCase.want)
			}
		})
	}
}

func TestArgs_UnreadableProject(t *testing.T) {
	t.Parallel()

	if got := Args(t.TempDir(), slices.Values([]string{"pyproject.toml"})); got != nil {
		t.Fatalf("Args() = %q, want none", got)
	}
}
