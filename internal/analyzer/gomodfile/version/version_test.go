package version

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		path  string
		src   string
		wants []string
	}{
		{"minor version only", "go.mod", "module acme.test/a\n\ngo 1.26\n", nil},
		{"release candidate is not a patch", "go.mod", "module acme.test/a\n\ngo 1.27rc1\n", nil},
		{
			"patch version", "go.mod", "module acme.test/a\n\ngo 1.26.1\n",
			[]string{"go.mod:3: go directive 1.26.1 pins a patch version"},
		},
		{
			"toolchain line", "go.mod", "module acme.test/a\n\ngo 1.26\n\ntoolchain go1.26.1\n",
			[]string{"go.mod:5: toolchain directive go1.26.1 pins a toolchain"},
		},
		{
			"both in a nested module", "svc/go.mod",
			"module acme.test/a\n\ngo 1.26.1\ntoolchain go1.26.1\n",
			[]string{
				"svc/go.mod:3: go directive 1.26.1 pins a patch version",
				"svc/go.mod:4: toolchain directive go1.26.1 pins a toolchain",
			},
		},
		{
			"malformed file is a config finding", "go.mod", "module\ngo 1.26.1 extra extra\n",
			[]string{"go.mod:0: go.mod cannot be parsed"},
		},
		{"other files are ignored", "go.sum", "go 1.26.1\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			full := filepath.Join(dir, testCase.path)
			if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
				t.Fatalf("mkdir: %v", err)
			}
			if err := os.WriteFile(full, []byte(testCase.src), 0o600); err != nil {
				t.Fatalf("write: %v", err)
			}
			ctx := &pass.Context{
				ProjectDir:   dir,
				Sources:      source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs())),
				ChangedFiles: []pass.FileChange{{Path: testCase.path, Extension: ".mod"}},
			}
			var got []string
			for _, found := range NewAnalyzer().Analyze(ctx) {
				got = append(got, fmt.Sprintf("%s:%d: %s", found.File, found.Line, found.Message))
			}
			if len(got) != len(testCase.wants) {
				t.Fatalf("got %v, want %v", got, testCase.wants)
			}
			for idx, want := range testCase.wants {
				if got[idx] != want {
					t.Errorf("finding %d = %q, want %q", idx, got[idx], want)
				}
			}
		})
	}
}
