package filesize

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyzeInfraAndKotlin(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x\n", 400)
	testCases := []struct {
		name string
		path string
		body string
		want int
	}{
		{"hcl", "main.tf", long, 1},
		{"tfvars", "prod.tfvars", long, 1},
		{"hcl file", "atlas.hcl", long, 1},
		{"nix", "default.nix", long, 1},
		{"kotlin", "Main.kt", long, 1},
		{"kotlin script", "build.gradle.kts", long, 1},
		{"short hcl", "main.tf", "x\n", 0},
		{"short nix", "default.nix", "x\n", 0},
		{"short kotlin", "Main.kt", "x\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			if err := os.WriteFile(
				filepath.Join(dir, testCase.path),
				[]byte(testCase.body),
				0o600,
			); err != nil {
				t.Fatalf("seed: %v", err)
			}
			ctx := &pass.Context{
				ProjectDir: dir,
				Sources:    source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs())),
				ChangedFiles: []pass.FileChange{
					{Path: testCase.path, Extension: filepath.Ext(testCase.path)},
				},
			}
			if got := NewAnalyzer().Analyze(ctx); len(got) != testCase.want {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.want, got)
			}
		})
	}
}
