package detect

import "testing"

func TestDetect_OnlyUntargeted(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files []string
		want  bool
	}{
		{name: "terraform only", files: []string{"main.tf", "vars.tf"}, want: true},
		{name: "markdown only", files: []string{"README.md", "docs/a.md"}, want: true},
		{
			name:  "nix terraform hcl shell and yaml",
			files: []string{"flake.nix", "a/main.tf", "b/x.hcl", "run.sh", "ci.yaml"},
			want:  true,
		},
		{name: "empty repo", files: nil, want: false},
		{name: "only unknown files", files: []string{"LICENSE", ".gitignore"}, want: false},
		{
			name:  "go source without a marker",
			files: []string{"main.tf", "a/b/main.go"},
			want:  false,
		},
		{name: "typescript source", files: []string{"README.md", "src/a.ts"}, want: false},
		{name: "go module marker", files: []string{"go.mod", "README.md"}, want: false},
		{name: "python marker", files: []string{"pyproject.toml", "README.md"}, want: false},
		{name: "node marker", files: []string{"package.json", "README.md"}, want: false},
		{name: "rust marker", files: []string{"Cargo.toml", "README.md"}, want: false},
		{name: "dart marker", files: []string{"pubspec.yaml", "README.md"}, want: false},
		{name: "typescript marker", files: []string{"tsconfig.json", "README.md"}, want: false},
		{name: "svelte marker", files: []string{"svelte.config.js", "README.md"}, want: false},
		{
			name:  "nested marker",
			files: []string{"svc/api/pyproject.toml", "README.md"},
			want:  false,
		},
		{
			name:  "go module deeper than the depth limit",
			files: []string{"a/b/c/d/e/go.mod", "README.md"},
			want:  false,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, err := Detect(t.TempDir(), Options{
				Lister: fakeLister{files: testCase.files}, MaxDepth: DefaultMaxDepth,
			})
			if err != nil {
				t.Fatalf("Detect: %v", err)
			}
			if got.OnlyUntargeted != testCase.want {
				t.Errorf("OnlyUntargeted = %v, want %v", got.OnlyUntargeted, testCase.want)
			}
		})
	}
}
