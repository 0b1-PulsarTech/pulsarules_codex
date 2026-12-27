package unusedexport

import (
	"maps"
	"testing"
)

const (
	goLibrarySource = "package lib\n\nfunc Lone() {}\n"
	goLibraryModule = "module acme.test/lib\n"
)

func goLibraryFiles(extra map[string]string) map[string]string {
	files := map[string]string{"go.mod": goLibraryModule, "a.go": goLibrarySource}
	maps.Copy(files, extra)
	return files
}

func TestAnalyze_PublishedLibraries(t *testing.T) {
	t.Parallel()

	runExemptionCases(t, publishedGoLibraries())
	runExemptionCases(t, publishedGoModuleRules())
	runExemptionCases(t, publishedNodeLibraries())
	runExemptionCases(t, publishedDartLibraries())
	runExemptionCases(t, publishedPythonLibraries())
}

func publishedGoLibraries() []exemptionCase {
	const program = "package main\n\nfunc main() {}\n"
	flaggedGo := []string{"a.go:3"}
	return []exemptionCase{
		{"go library", goLibraryFiles(nil), nil},
		{
			"go library with a tool",
			goLibraryFiles(map[string]string{"tools/gen/main.go": program}),
			nil,
		},
		{
			"go library with an ignored program",
			goLibraryFiles(map[string]string{"gen.go": "//go:build ignore\n\n" + program}),
			nil,
		},
		{
			"go library with a skipped folder",
			goLibraryFiles(map[string]string{"_old/main.go": program}),
			nil,
		},
		{
			"go application",
			goLibraryFiles(map[string]string{"cmd/app/main.go": program}),
			flaggedGo,
		},
		{
			"go library with a benchmark command",
			goLibraryFiles(map[string]string{"benchmark/cmd/x/main.go": program}),
			nil,
		},
		{
			"go library with a bench program",
			goLibraryFiles(map[string]string{"bench/main.go": program}),
			nil,
		},
		{
			"go library with a benchmarks program",
			goLibraryFiles(map[string]string{"benchmarks/main.go": program}),
			nil,
		},
	}
}

func publishedGoModuleRules() []exemptionCase {
	flaggedGo := []string{"a.go:3"}
	return []exemptionCase{
		{
			"go module without a host",
			map[string]string{"go.mod": "module app\n", "a.go": goLibrarySource},
			flaggedGo,
		},
		{
			"go module unreadable",
			map[string]string{"go.mod": "???\n", "a.go": goLibrarySource},
			nil,
		},
		{"go without a manifest", map[string]string{"a.go": goLibrarySource}, flaggedGo},
		{
			"go internal package of a library",
			map[string]string{"go.mod": goLibraryModule, "internal/b/b.go": goLibrarySource},
			[]string{"internal/b/b.go:3"},
		},
	}
}

func publishedNodeLibraries() []exemptionCase {
	const script = "export function lone() {}\n"
	node := func(manifest string) map[string]string {
		return map[string]string{"package.json": manifest, "src/a.ts": script}
	}
	flaggedNode := []string{"src/a.ts:1"}
	return []exemptionCase{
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
	}
}

func publishedDartLibraries() []exemptionCase {
	dart := func(manifest string) map[string]string {
		return map[string]string{"pubspec.yaml": manifest, "lib/a.dart": "void lone() {}\n"}
	}
	flagged := []string{"lib/a.dart:1"}
	return []exemptionCase{
		{"dart library", dart("name: x\n"), nil},
		{"dart unpublished", dart("name: x\npublish_to: none\n"), flagged},
		{
			"dart application",
			map[string]string{
				"pubspec.yaml": "name: x\n", "lib/a.dart": "void lone() {}\n",
				"lib/main.dart": "void main() {}\n",
			},
			flagged,
		},
		{
			"dart path dependency is unpublished",
			dart("name: x\ndependencies:\n  core:\n    path: ../core\n"),
			flagged,
		},
		{
			"dart version dependency is published",
			dart("name: x\ndependencies:\n  core: ^1.0.0\n"),
			nil,
		},
		{
			"dart git dependency path is published",
			dart("name: x\ndependencies:\n  core:\n    git:\n      url: x\n      path: sub\n"),
			nil,
		},
		{
			"dart dev path dependency is published",
			dart("name: x\ndev_dependencies:\n  core:\n    path: ../core\n"),
			nil,
		},
		{"dart empty dependencies is published", dart("name: x\ndependencies: {}\n"), nil},
		{"dart null dependencies is published", dart("name: x\ndependencies:\n"), nil},
		{"dart null dependency is published", dart("name: x\ndependencies:\n  core:\n"), nil},
	}
}

func publishedPythonLibraries() []exemptionCase {
	const python = "def lone():\n    return 1\n"
	return []exemptionCase{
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
	}
}
