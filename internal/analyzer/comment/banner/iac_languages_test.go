package banner

import "testing"

func TestAnalyzeInfraAndKotlin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		path   string
		source string
		want   int
	}{
		{"hcl hash", "main.tf", "# Module banner\nresource \"a\" \"b\" {}\n", 1},
		{"hcl slashes", "main.tf", "// Module banner\nresource \"a\" \"b\" {}\n", 1},
		{"hcl block", "main.tf", "/* Module banner */\nresource \"a\" \"b\" {}\n", 1},
		{"tfvars", "prod.tfvars", "# Banner\nregion = \"x\"\n", 1},
		{"hcl file", "atlas.hcl", "# Banner\nenv {}\n", 1},
		{"nix hash", "default.nix", "# Module banner\n{ }\n", 1},
		{"nix block", "default.nix", "/* Module banner */\n{ }\n", 1},
		{"kotlin line", "Main.kt", "// Copyright acme\nfun main() {}\n", 1},
		{"kotlin block", "Main.kt", "/* Copyright acme */\nfun main() {}\n", 1},
		{"kotlin script", "build.gradle.kts", "// Banner\nplugins {}\n", 1},
		{"hcl code first", "main.tf", "resource \"a\" \"b\" {}\n# why this\n", 0},
		{"nix code first", "default.nix", "{ }\n# why this\n", 0},
		{"kotlin code first", "Main.kt", "fun main() {}\n// why this\n", 0},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyzeSource(t, testCase.path, testCase.source, nil)
			if len(got) != testCase.want {
				t.Fatalf("findings = %d, want %d: %+v", len(got), testCase.want, got)
			}
		})
	}
}
