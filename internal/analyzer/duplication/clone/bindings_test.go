package clone

import (
	"strings"
	"testing"
)

func TestAnalyze_BindingsSplitTheGroup(t *testing.T) {
	t.Parallel()

	const goConfig = "import \"example.com/%s/config\"\n\n" +
		"func loadConfig(path string) string { return config.Load(path) }\n"
	const dartConfig = "import 'package:%s/config.dart' as config;\n\n" +
		"String loadConfig(String path, String fallback) {\n" +
		"  return config.load(path) ?? fallback;\n}\n"
	testCases := []struct {
		name  string
		kind  fixtureKind
		files map[string]string
		want  []string
	}{
		{
			name: "different modules with the same alias",
			kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": "package aa\n\n" + strings.ReplaceAll(goConfig, "%s", "aa"),
				"bb/bb.go": "package bb\n\n" + strings.ReplaceAll(goConfig, "%s", "bb"),
				"cc/cc.go": "package cc\n\n" + strings.ReplaceAll(goConfig, "%s", "cc"),
			},
		},
		{
			name: "the same module keeps the group",
			kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": "package aa\n\n" + strings.ReplaceAll(goConfig, "%s", "shared"),
				"bb/bb.go": "package bb\n\n" + strings.ReplaceAll(goConfig, "%s", "shared"),
			},
			want: []string{"aa/aa.go:5", "bb/bb.go:5"},
		},
		{
			name: "TypeScript packages with one alias stay apart",
			kind: fixtureScript,
			files: map[string]string{
				"aa/a.ts": "import config from 'pkg-aa';\n\n" + scriptBody(),
				"bb/b.ts": "import config from 'pkg-bb';\n\n" + scriptBody(),
				"cc/c.ts": "import config from 'pkg-cc';\n\n" + scriptBody(),
			},
		},
		{
			name: "Dart prefixes with different packages stay apart",
			kind: fixtureDart,
			files: map[string]string{
				"aa/a.dart": strings.ReplaceAll(dartConfig, "%s", "aa"),
				"bb/b.dart": strings.ReplaceAll(dartConfig, "%s", "bb"),
				"cc/c.dart": strings.ReplaceAll(dartConfig, "%s", "cc"),
			},
		},
		{
			name: "relative imports resolve from the root",
			kind: fixtureScript,
			files: map[string]string{
				"aa/a.ts": "import config from '../shared/config';\n\n" + scriptBody(),
				"bb/b.ts": "import config from '../shared/config';\n\n" + scriptBody(),
			},
			want: []string{"aa/a.ts:3", "bb/b.ts:3"},
		},
		{
			name: "one relative literal from two folders stays apart",
			kind: fixtureScript,
			files: map[string]string{
				"aa/a.ts": "import config from './config';\n\n" + scriptBody(),
				"bb/b.ts": "import config from './config';\n\n" + scriptBody(),
			},
		},
		{
			name: "Go major version suffix keeps the package name",
			kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": "package aa\n\n" + strings.ReplaceAll(
					goConfig,
					"%s/config",
					"aa/config/v2",
				),
				"bb/bb.go": "package bb\n\n" + strings.ReplaceAll(
					goConfig,
					"%s/config",
					"bb/config/v2",
				),
			},
		},
		{
			name: "Go dotted version suffix keeps the package name",
			kind: fixtureGo,
			files: map[string]string{
				"aa/aa.go": "package aa\n\n" + strings.ReplaceAll(
					goConfig,
					"%s/config",
					"aa/config.v3",
				),
				"bb/bb.go": "package bb\n\n" + strings.ReplaceAll(
					goConfig,
					"%s/config",
					"bb/config.v3",
				),
			},
		},
		{
			name: "relative imports pointing elsewhere stay apart",
			kind: fixtureScript,
			files: map[string]string{
				"aa/a.ts": "import config from '../shared/config';\n\n" + scriptBody(),
				"bb/b.ts": "import config from '../other/config';\n\n" + scriptBody(),
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := spotsFor(t, testCase.kind, testCase.files)
			if strings.Join(got, ",") != strings.Join(testCase.want, ",") {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

func scriptBody() string {
	return "export function load(path: string): string { return config.Load(path); }\n"
}
