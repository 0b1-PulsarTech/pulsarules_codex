package blocksize

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeInfraAndKotlin(t *testing.T) {
	t.Parallel()

	lines := func(prefix string) string {
		return strings.Repeat(prefix+" explains one more thing\n", 4)
	}
	testCases := []struct {
		name   string
		path   string
		source string
		want   int
	}{
		{"hcl hash", "main.tf", lines("#") + "resource \"a\" \"b\" {}\n", 1},
		{"hcl slashes", "main.tf", lines("//") + "resource \"a\" \"b\" {}\n", 1},
		{"hcl block", "main.tf", "/*\na\nb\nc\nd\n*/\nresource \"a\" \"b\" {}\n", 1},
		{"tfvars", "prod.tfvars", lines("#") + "region = \"x\"\n", 1},
		{"hcl file", "atlas.hcl", lines("#") + "env {}\n", 1},
		{"nix hash", "default.nix", lines("#") + "{ }\n", 1},
		{"nix block", "default.nix", "/*\na\nb\nc\nd\n*/\n{ }\n", 1},
		{"kotlin line", "Main.kt", lines("//") + "fun main() {}\n", 1},
		{"kotlin block", "Main.kt", "/*\na\nb\nc\nd\n*/\nfun main() {}\n", 1},
		{"kotlin script", "build.gradle.kts", lines("//") + "plugins {}\n", 1},
		{"short hcl", "main.tf", "# one\n# two\nresource \"a\" \"b\" {}\n", 0},
		{"string lines are no comment", "main.tf", "d = <<-EOT\n" + lines("#") + "EOT\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{testCase.path: testCase.source})
			if got := NewAnalyzer().Analyze(ctx); len(got) != testCase.want {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.want, got)
			}
		})
	}
}
