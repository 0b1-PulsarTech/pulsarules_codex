package importresolve

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestIndexResolve(t *testing.T) {
	t.Parallel()
	paths := []string{
		"web/src/lib/a.ts", "web/src/lib/b/index.ts", "web/src/lib/c.svelte",
		"py/pkg/mod.py", "py/pkg/sub/__init__.py", "py/other/mod.py",
	}
	index := New(paths, func(string) ([]byte, bool) { return nil, false })
	testCases := []struct {
		name     string
		importer string
		lang     language.ID
		literal  string
		want     string
		isFound  bool
	}{
		{
			"relative file",
			"web/src/lib/x.ts",
			language.TypeScript,
			"'./a'",
			"web/src/lib/a.ts",
			true,
		},
		{
			"relative index",
			"web/src/lib/x.ts",
			language.TypeScript,
			"./b",
			"web/src/lib/b/index.ts",
			true,
		},
		{
			"js suffix maps to ts",
			"web/src/lib/x.ts",
			language.TypeScript,
			"./a.js",
			"web/src/lib/a.ts",
			true,
		},
		{
			"kit lib",
			"web/src/routes/p.ts",
			language.TypeScript,
			"$lib/c",
			"web/src/lib/c.svelte",
			true,
		},
		{"package specifier", "web/src/lib/x.ts", language.TypeScript, "react", "", false},
		{"python relative", "py/pkg/x.py", language.Python, ".mod", "py/pkg/mod.py", true},
		{"python parent", "py/pkg/sub/x.py", language.Python, "..mod", "py/pkg/mod.py", true},
		{"python package", "py/pkg/x.py", language.Python, ".sub", "py/pkg/sub/__init__.py", true},
		{
			"python absolute unique",
			"py/x.py",
			language.Python,
			"pkg.sub",
			"py/pkg/sub/__init__.py",
			true,
		},
		{"python absolute ambiguous", "py/x.py", language.Python, "mod", "", false},
	}
	for _, testCase := range testCases {
		got, isFound := index.Resolve(testCase.importer, testCase.lang, testCase.literal)
		if got != testCase.want || isFound != testCase.isFound {
			t.Errorf("%s: got (%q, %v), want (%q, %v)",
				testCase.name, got, isFound, testCase.want, testCase.isFound)
		}
	}
}

func TestPythonRelative(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		module     string
		want       string
		isRelative bool
	}{
		{".a.b", "py/pkg/a/b", true},
		{"..a", "py/a", true},
		{".", "py/pkg", true},
		{"a.b", "", false},
	}
	for _, testCase := range testCases {
		got, isRelative := PythonRelative("py/pkg/x.py", testCase.module)
		if got != testCase.want || isRelative != testCase.isRelative {
			t.Errorf("%s: got (%q, %v), want (%q, %v)",
				testCase.module, got, isRelative, testCase.want, testCase.isRelative)
		}
	}
}
