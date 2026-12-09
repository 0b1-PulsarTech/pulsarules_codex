package character

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyzeInfraAndKotlin(t *testing.T) {
	t.Parallel()

	const (
		zeroWidth = "x\u200By"
		emDash    = "x\u2014y"
	)
	testCases := []struct {
		name     string
		path     string
		body     string
		wantText int
		wantTypo int
	}{
		{"hcl hash comment", "main.tf", "# " + zeroWidth + "\nvariable \"a\" {}\n", 1, 0},
		{"hcl slash comment", "main.tf", "// " + emDash + "\nvariable \"a\" {}\n", 0, 1},
		{"hcl string", "main.tf", "d = \"" + zeroWidth + "\"\n", 1, 0},
		{"tfvars", "prod.tfvars", "# " + emDash + "\n", 0, 1},
		{"hcl file", "atlas.hcl", "# " + zeroWidth + "\n", 1, 0},
		{"nix comment", "default.nix", "# " + zeroWidth + "\n{ }\n", 1, 0},
		{"nix dash", "default.nix", "# " + emDash + "\n{ }\n", 0, 1},
		{"nix block", "default.nix", "/* " + emDash + " */\n{ }\n", 0, 1},
		{"kotlin line", "Main.kt", "// " + emDash + "\nfun main() {}\n", 0, 1},
		{"kotlin block", "Main.kt", "/* " + zeroWidth + " */\nfun main() {}\n", 1, 0},
		{"kotlin script", "build.gradle.kts", "// " + emDash + "\nplugins {}\n", 0, 1},
		{"clean kotlin", "Main.kt", "// plain\nfun main() {}\n", 0, 0},
		{"clean hcl", "main.tf", "# plain\nvariable \"a\" {}\n", 0, 0},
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
			if got := NewTextAnalyzer().Analyze(ctx); len(got) != testCase.wantText {
				t.Errorf("text-markers = %d, want %d: %+v", len(got), testCase.wantText, got)
			}
			if got := NewTypographicAnalyzer().Analyze(ctx); len(got) != testCase.wantTypo {
				t.Errorf("typographic-markers = %d, want %d: %+v", len(got), testCase.wantTypo, got)
			}
		})
	}
}
