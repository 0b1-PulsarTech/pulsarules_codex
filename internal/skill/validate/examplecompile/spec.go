package examplecompile

import (
	"fmt"
	"slices"
	"strings"
)

type spec struct {
	lang    Lang
	tool    string
	ext     string
	format  string
	args    []string
	support map[string]string
	suffix  string
	env     func(dir string) []string
	// A snippet of statements has no declaration to parse, so it is retried inside a body.
	bodyPrefix string
	bodySuffix string
	// An example is an excerpt: a name or module it assumes from the page is not a failure.
	assumed []string
}

func (tool spec) skips(code string) bool {
	return slices.ContainsFunc(tool.assumed, func(prefix string) bool {
		return strings.HasPrefix(code, prefix)
	})
}

func specs() []spec {
	const tsconfig = `{
  "compilerOptions": {
    "strict": true,
    "noEmit": true,
    "target": "esnext",
    "module": "esnext",
    "moduleResolution": "bundler",
    "lib": ["esnext", "dom"],
    "skipLibCheck": true,
    "types": []
  },
  "include": ["*.ts"]
}
`
	const pubspec = "name: examples\npublish_to: none\nenvironment:\n  sdk: ^3.0.0\n"
	return []spec{
		{
			lang:    TypeScript,
			tool:    "tsgo",
			ext:     ".ts",
			format:  "tsc-text",
			args:    []string{"--noEmit", "--pretty", "false", "-p", "tsconfig.json"},
			support: map[string]string{"tsconfig.json": tsconfig},
			// An empty export makes each file a module, so top-level names never collide.
			suffix: "\nexport {};\n",
			assumed: []string{
				"ts2304",
				"ts2307",
				"ts2552",
				"ts2591",
				"ts2593",
				"ts2882",
				"ts7006",
				"ts7031",
			},
		},
		{
			lang: Python, tool: "ruff", ext: ".py", format: "ruff-check-json",
			args: []string{
				"check", "--isolated", "--output-format=json", "--select", "E4,E7,E9,F", ".",
			},
			env:     func(dir string) []string { return []string{"RUFF_TOOLS_ROOT=" + dir} },
			assumed: []string{"f821"},
		},
		{
			lang: Dart, tool: "dart", ext: ".dart", format: "dart-analyze-json",
			args:       []string{"analyze", "--format=json", "."},
			support:    map[string]string{"pubspec.yaml": pubspec},
			bodyPrefix: "Future<void> main() async {\n",
			bodySuffix: "\n}\n",
			assumed: []string{
				"undefined_", "uri_does_not_exist", "creation_with_non_type",
				"non_type_as_type_argument", "type_test_with_undefined_name", "unused_",
			},
		},
	}
}

func (tool spec) fileName(index int) string {
	return fmt.Sprintf("ex_%04d%s", index, tool.ext)
}
