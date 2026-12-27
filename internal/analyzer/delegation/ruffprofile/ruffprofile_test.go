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

func TestArgs_OneOwnerPerSubject(t *testing.T) {
	t.Parallel()

	args := Args(t.TempDir(), maps.Keys(map[string]string{"app/a.py": ""}))
	selected := codesOf(args, "--extend-select=")
	ignored := codesOf(args, "--ignore=")
	testCases := []struct {
		subject             string
		codes               []string
		isSelected, isMuted bool
	}{
		{"swallowed-error owns dropped errors", []string{"BLE001", "S110", "S112"}, false, true},
		{
			"interpolated-log owns built messages",
			[]string{"G001", "G002", "G003", "G004"},
			false,
			false,
		},
		{"ruff owns the cause of a raise", []string{"B904"}, true, false},
		{"secret names have no useful check", []string{"S105", "S106", "S107"}, false, false},
		{"frameworks dictate unused arguments", []string{"ARG001", "ARG002"}, false, false},
		{"ruff owns certificate checks", []string{"S323", "S501"}, true, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.subject, func(t *testing.T) {
			t.Parallel()

			for _, code := range testCase.codes {
				isSelected, isMuted := slices.Contains(
					selected,
					code,
				), slices.Contains(
					ignored,
					code,
				)
				if isSelected != testCase.isSelected || isMuted != testCase.isMuted {
					t.Errorf("%s selected = %v, ignored = %v; want %v, %v",
						code, isSelected, isMuted, testCase.isSelected, testCase.isMuted)
				}
			}
		})
	}
}

func TestArgs_KeepsSuppressionOfOwnedCodes(t *testing.T) {
	t.Parallel()

	const want = `--config=lint.external=["BLE001","S110","S112"]`
	args := Args(t.TempDir(), maps.Keys(map[string]string{"app/a.py": ""}))
	if !slices.Contains(args, want) {
		t.Fatalf("Args() = %q, want %s", args, want)
	}
}

func codesOf(args []string, flag string) []string {
	for _, arg := range args {
		if list, isFlag := strings.CutPrefix(arg, flag); isFlag {
			return strings.Split(list, ",")
		}
	}
	return nil
}

func TestArgs_UnreadableProject(t *testing.T) {
	t.Parallel()

	if got := Args(t.TempDir(), slices.Values([]string{"pyproject.toml"})); got != nil {
		t.Fatalf("Args() = %q, want none", got)
	}
}
