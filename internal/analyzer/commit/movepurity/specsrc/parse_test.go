package specsrc

import (
	"slices"
	"testing"
)

func TestParse(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		file      string
		src       string
		wantSpecs []string
	}{
		{
			name:      "script module slots only",
			file:      "a.ts",
			src:       "import a from './a';\nimport './side';\nexport * from \"../b\";\nconst x = './not';\n",
			wantSpecs: []string{"./a", "./side", "../b"},
		},
		{
			name:      "script calls and comments",
			file:      "a.js",
			src:       "// import x from './c'\nconst m = await import('./d');\nconst r = require('./e');\n",
			wantSpecs: []string{"./d", "./e"},
		},
		{
			name:      "template literal is not a specifier",
			file:      "a.ts",
			src:       "import x from `./t`;\n",
			wantSpecs: nil,
		},
		{
			name:      "python from imports",
			file:      "a.py",
			src:       "from .a import b\nimport os\n    from ..c import (\n    d)\n\"\"\"\nfrom .doc import x\n\"\"\"\n",
			wantSpecs: []string{".a", "..c"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, isParsed := Parse(testCase.file, testCase.src)
			if !isParsed || !slices.Equal(got.Specs, testCase.wantSpecs) {
				t.Fatalf("specs = %q (parsed %v), want %q", got.Specs, isParsed, testCase.wantSpecs)
			}
		})
	}
}

func TestStem(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		importer  string
		spec      string
		want      string
		wantLocal bool
	}{
		{"script sibling", "src/a/x.ts", "./y", "src/a/y", true},
		{"script extension stripped", "src/a/x.ts", "../y.js", "src/y", true},
		{"script index folded", "src/a/x.ts", "./dir/index", "src/a/dir", true},
		{"script package", "src/a/x.ts", "react", "", false},
		{"python sibling package", "app/a/x.py", ".", "app/a", true},
		{"python parent module", "app/a/x.py", "..core.base", "app/core/base", true},
		{"python absolute", "app/a/x.py", "acme.core", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, isLocal := Stem(testCase.importer, testCase.spec)
			if got != testCase.want || isLocal != testCase.wantLocal {
				t.Fatalf(
					"Stem() = %q, %v, want %q, %v",
					got,
					isLocal,
					testCase.want,
					testCase.wantLocal,
				)
			}
		})
	}
}
