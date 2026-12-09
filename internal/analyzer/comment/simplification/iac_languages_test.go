package simplification

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeInfraAndKotlin(t *testing.T) {
	t.Parallel()

	const phrase = "simplification: skip the rare case."
	testCases := []struct {
		name   string
		path   string
		source string
		want   int
	}{
		{"hcl hash", "main.tf", "# " + phrase + "\nresource \"a\" \"b\" {}\n", 1},
		{"hcl slashes", "main.tf", "// " + phrase + "\nresource \"a\" \"b\" {}\n", 1},
		{
			"hcl block is no line marker",
			"main.tf",
			"/* " + phrase + " */\nresource \"a\" \"b\" {}\n",
			0,
		},
		{"tfvars hash", "prod.tfvars", "# " + phrase + "\nregion = \"x\"\n", 1},
		{"hcl file", "atlas.hcl", "# " + phrase + "\nenv {}\n", 1},
		{"hcl string is no comment", "main.tf", "d = \"" + phrase + "\"\n", 0},
		{"nix hash", "default.nix", "# " + phrase + "\n{ }\n", 1},
		{"nix block is no line marker", "default.nix", "/* " + phrase + " */\n{ }\n", 0},
		{"nix string is no comment", "default.nix", "d = \"" + phrase + "\";\n", 0},
		{"kotlin line", "Main.kt", "// " + phrase + "\nfun main() {}\n", 1},
		{"kotlin block is no line marker", "Main.kt", "/* " + phrase + " */\nfun main() {}\n", 0},
		{"kotlin script", "build.gradle.kts", "// " + phrase + "\nplugins {}\n", 1},
		{"kotlin string is no comment", "Main.kt", "val d = \"" + phrase + "\"\n", 0},
		{"clean hcl", "main.tf", "# creates the zone\nresource \"a\" \"b\" {}\n", 0},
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
