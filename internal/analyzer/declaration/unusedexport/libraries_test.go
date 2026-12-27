package unusedexport

import (
	"maps"
	"testing"
)

func TestAnalyze_PublishedLibraries(t *testing.T) {
	t.Parallel()

	const script = "export function lone() {}\n"
	const python = "def lone():\n    return 1\n"
	const golang = "package lib\n\nfunc Lone() {}\n"
	const program = "package main\n\nfunc main() {}\n"
	const goModule = "module acme.test/lib\n"
	node := func(manifest string) map[string]string {
		return map[string]string{"package.json": manifest, "src/a.ts": script}
	}
	module := func(extra map[string]string) map[string]string {
		files := map[string]string{"go.mod": goModule, "a.go": golang}
		maps.Copy(files, extra)
		return files
	}
	flaggedNode, flaggedGo := []string{"src/a.ts:1"}, []string{"a.go:3"}
	runExemptionCases(t, []exemptionCase{
		{"go library", module(nil), nil},
		{"go library with a tool", module(map[string]string{"tools/gen/main.go": program}), nil},
		{
			"go library with an ignored program",
			module(map[string]string{"gen.go": "//go:build ignore\n\n" + program}),
			nil,
		},
		{
			"go library with a skipped folder",
			module(map[string]string{"_old/main.go": program}),
			nil,
		},
		{"go application", module(map[string]string{"cmd/app/main.go": program}), flaggedGo},
		{
			"go library with a benchmark command",
			module(map[string]string{"benchmark/cmd/x/main.go": program}),
			nil,
		},
		{
			"go library with a bench program",
			module(map[string]string{"bench/main.go": program}),
			nil,
		},
		{
			"go library with a benchmarks program",
			module(map[string]string{"benchmarks/main.go": program}),
			nil,
		},
		{
			"go module without a host",
			map[string]string{"go.mod": "module app\n", "a.go": golang},
			flaggedGo,
		},
		{"go module unreadable", map[string]string{"go.mod": "???\n", "a.go": golang}, nil},
		{"go without a manifest", map[string]string{"a.go": golang}, flaggedGo},
		{
			"go internal package of a library",
			map[string]string{"go.mod": goModule, "internal/b/b.go": golang},
			[]string{"internal/b/b.go:3"},
		},
		{"node exports", node(`{"name":"x","exports":"./a.js"}`), nil},
		{"node private", node(`{"name":"x","private":true,"exports":"./a.js"}`), flaggedNode},
		{"node main alone", node(`{"name":"x","main":"index.js"}`), flaggedNode},
		{"node without a name", node(`{"type":"module"}`), flaggedNode},
		{"node unreadable", node("{oops"), nil},
		{
			"nearest node manifest wins",
			map[string]string{
				"package.json":            `{"name":"x","private":true}`,
				"packages/l/package.json": `{"name":"l","types":"a.d.ts"}`,
				"packages/l/src/a.ts":     "export function other() {}\n", "src/a.ts": script,
			},
			flaggedNode,
		},
		{
			"dart library",
			map[string]string{"pubspec.yaml": "name: x\n", "lib/a.dart": "void lone() {}\n"},
			nil,
		},
		{
			"dart unpublished",
			map[string]string{
				"pubspec.yaml": "name: x\npublish_to: none\n",
				"lib/a.dart":   "void lone() {}\n",
			},
			[]string{"lib/a.dart:1"},
		},
		{
			"dart application",
			map[string]string{
				"pubspec.yaml": "name: x\n", "lib/a.dart": "void lone() {}\n",
				"lib/main.dart": "void main() {}\n",
			},
			[]string{"lib/a.dart:1"},
		},
		{
			"python with index links",
			map[string]string{
				"pyproject.toml": "[project]\nname='x'\n[project.urls]\nSource='https://acme.test'\n",
				"mod.py":         python,
			},
			nil,
		},
		{
			"python application",
			map[string]string{
				"pyproject.toml": "[build-system]\nrequires=[]\n[project]\nname='x'\nclassifiers=['A']\n",
				"mod.py":         python,
			},
			[]string{"mod.py:1"},
		},
	})
}
