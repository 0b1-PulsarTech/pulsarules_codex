package nolint

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadLinterSet(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, file, content string
		linter              string
		wantEnabled         bool
		wantErr             bool
	}{
		{"standard is the default", ".golangci.yml", "version: \"2\"\n", "errcheck", true, false},
		{"fast preset", ".golangci.yml", "linters:\n  default: fast\n", "funlen", true, false},
		{
			"fast omits typed",
			".golangci.yml",
			"linters:\n  default: fast\n",
			"gocritic",
			false,
			false,
		},
		{"all", ".golangci.yml", "linters:\n  default: all\n", "gocritic", true, false},
		{
			"custom linter under all",
			".golangci.yml",
			"linters:\n  default: all\n  settings:\n    custom:\n      mine: {}\n",
			"mine",
			true,
			false,
		},
		{"v1 enable-all", ".golangci.yml", "linters:\n  enable-all: true\n", "lll", true, false},
		{
			"v1 disable-all",
			".golangci.yml",
			"linters:\n  disable-all: true\n",
			"unused",
			false,
			false,
		},
		{
			"formatter",
			".golangci.yml",
			"formatters:\n  enable: [golines]\n",
			"golines",
			true,
			false,
		},
		{"toml", ".golangci.toml", "[linters]\nenable = [\"lll\"]\n", "lll", true, false},
		{"json", ".golangci.json", `{"linters":{"enable":["lll"]}}`, "lll", true, false},
		{"broken", ".golangci.yml", "linters: [", "lll", false, true},
		{"no config", "other.yml", "", "errcheck", false, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			path := filepath.Join(dir, testCase.file)
			if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
				t.Fatal(err)
			}
			got, err := readLinterSet(dir, "")
			if (err != nil) != testCase.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, testCase.wantErr)
			}
			if got.enabled[testCase.linter] != testCase.wantEnabled {
				t.Errorf("enabled[%s] = %v, want %v", testCase.linter, !testCase.wantEnabled,
					testCase.wantEnabled)
			}
		})
	}
}
