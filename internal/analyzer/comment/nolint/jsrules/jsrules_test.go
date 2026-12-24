package jsrules

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type lookupCase struct {
	name  string
	files map[string]string
	rule  string
	want  string
}

func runLookupCases(t *testing.T, tool Tool, filePath string, testCases []lookupCase) {
	t.Helper()

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			for name, content := range testCase.files {
				full := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			lookup := Read(source.NewProvider(dir, source.SkipSet{}), tool, filePath)
			if got := lookup(testCase.rule); got != testCase.want {
				t.Fatalf("config = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestToolFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, directive string
		want            Tool
		wantJS          bool
	}{
		{"eslint next line", "eslint-disable-next-line", ESLint, true},
		{"biome file wide", "biome-ignore-all", Biome, true},
		{"svelte", "svelte-ignore", Svelte, true},
		{"dart", "ignore", "", false},
		{"python", "noqa", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, isJS := ToolFor(testCase.directive)
			if got != testCase.want || isJS != testCase.wantJS {
				t.Fatalf("got %q %v, want %q %v", got, isJS, testCase.want, testCase.wantJS)
			}
		})
	}
}
