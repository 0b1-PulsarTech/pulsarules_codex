package detect

import (
	"slices"
	"testing"
)

type classifyCase struct {
	name  string
	files []string
	depth int
	want  []string
}

func runClassify(t *testing.T, testCases []classifyCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := classify(testCase.files, testCase.depth, 0).Set.Strings()
			if !slices.Equal(got, testCase.want) {
				t.Errorf(
					"classify(%v, %d) = %v, want %v",
					testCase.files,
					testCase.depth,
					got,
					testCase.want,
				)
			}
		})
	}
}

func TestClassify_Web(t *testing.T) {
	t.Parallel()

	testCases := []classifyCase{
		{name: "no files", files: nil, depth: 3, want: nil},
		{
			name:  "tooling-only package.json is not javascript",
			files: []string{"package.json", "README.md"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "eslint config is not a js source",
			files: []string{"package.json", "eslint.config.js"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "svelte config without svelte files is not javascript",
			files: []string{"package.json", "svelte.config.js"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "real source still counts beside a config",
			files: []string{"package.json", "eslint.config.mjs", "src/app.js"},
			depth: 3,
			want:  []string{"javascript"},
		},
		{
			name:  "package.json with js sources",
			files: []string{"package.json", "src/app.js"},
			depth: 3,
			want:  []string{"javascript"},
		},
		{
			name:  "tsconfig with ts sources is typescript only",
			files: []string{"package.json", "tsconfig.json", "src/app.ts", "eslint.config.js"},
			depth: 3,
			want:  []string{"typescript"},
		},
		{
			name:  "tsconfig without sources is nothing",
			files: []string{"tsconfig.json"},
			depth: 3,
			want:  nil,
		},
		{
			name: "svelte config ts with components",
			files: []string{
				"web/svelte.config.ts",
				"web/src/App.svelte",
				"web/package.json",
				"web/vite.config.js",
			},
			depth: 3,
			want:  []string{"svelte"},
		},
		{
			name: "sveltekit without a svelte config is svelte, not javascript",
			files: []string{
				"package.json", "vite.config.ts", "src/routes/+page.svelte", "src/lib/a.js",
			},
			depth: 3,
			want:  []string{"svelte"},
		},
		{
			name:  "package.json without components is still not svelte",
			files: []string{"package.json", "vite.config.ts"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "svelte config js without components",
			files: []string{"svelte.config.js"},
			depth: 3,
			want:  nil,
		},
	}
	runClassify(t, testCases)
}

func TestClassify(t *testing.T) {
	t.Parallel()

	testCases := []classifyCase{
		{
			name:  "pubspec without dart is nothing",
			files: []string{"pubspec.yaml"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "pubspec with deep dart sources",
			files: []string{"pubspec.yaml", "lib/src/a/b/c.dart"},
			depth: 3,
			want:  []string{"dart"},
		},
		{
			name:  "fresh go mod init is go",
			files: []string{"go.mod"},
			depth: 3,
			want:  []string{"go"},
		},
		{name: "go work alone is go", files: []string{"go.work"}, depth: 3, want: []string{"go"}},
		{
			name:  "cargo and pyproject need sources",
			files: []string{"Cargo.toml", "src/lib.rs", "pyproject.toml"},
			depth: 3,
			want:  []string{"rust"},
		},
		{
			name:  "python with sources",
			files: []string{"pkg/pyproject.toml", "pkg/mod/x.py"},
			depth: 3,
			want:  []string{"python"},
		},
		{
			name:  "go mod at depth 4 is excluded at 3",
			files: []string{"a/b/c/d/go.mod"},
			depth: 3,
			want:  nil,
		},
		{
			name:  "go mod at depth 4 is included at 5",
			files: []string{"a/b/c/d/go.mod"},
			depth: 5,
			want:  []string{"go"},
		},
	}
	runClassify(t, testCases)
}

func TestClassify_BoundedSourceReach(t *testing.T) {
	t.Parallel()

	files := []string{"pubspec.yaml", "a/b/c/d/e/f.dart"}
	if got := classify(files, 3, 0).Set.Strings(); !slices.Equal(got, []string{"dart"}) {
		t.Errorf("unbounded = %v, want [dart]", got)
	}
	if got := classify(files, 3, 4).Set.Strings(); len(got) != 0 {
		t.Errorf("bounded = %v, want none: sources lie beyond marker depth + 4", got)
	}
	near := []string{"pubspec.yaml", "a/b/c/d/f.dart"}
	if got := classify(near, 3, 4).Set.Strings(); !slices.Equal(got, []string{"dart"}) {
		t.Errorf("bounded near = %v, want [dart]", got)
	}
}
