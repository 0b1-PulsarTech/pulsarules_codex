package clone

import (
	"maps"
	"slices"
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

func TestAnalyze_ImportedNamesSplitTheGroup(t *testing.T) {
	t.Parallel()

	const (
		show = "export function show(path: string, extra: number): string " +
			"{ return db.read(path) + extra * 2; }\n"
		read = "\n\ndef read(path, fallback):\n" +
			"    return load(path) or load(fallback) or fallback\n"
		config = "\n\ndef read(path, fallback):\n" +
			"    return conf.load(path) or conf.load(fallback) or fallback\n"
		lazy = "def read(path, fallback):\n    from .settings import load\n\n" +
			"    return load(path) or load(fallback) or fallback\n"
		guarded = "try:\n    from %s import load\nexcept ImportError:\n    from slow import load"
		quoted  = "\n\n\ndef quote(path, extra):\n" +
			"    return urllib.parse.quote(path.strip().lower() + extra, safe=extra)\n"
		wrapped = "import {\n  store as db,\n} from '%s';\n"
	)
	testCases := []struct {
		name, left, right string
		body              string
		paths             []string
		extra             map[string]string
		want              []string
	}{
		{
			name: "named import from different folders", body: show,
			left: "import { db } from './fake';\n", right: "import { db } from './fake';\n",
			paths: []string{"aa/a.ts", "bb/b.ts"},
		},
		{
			name: "wrapped import from different packages", body: show,
			left:  strings.Replace(wrapped, "%s", "pkg-aa", 1),
			right: strings.Replace(wrapped, "%s", "pkg-bb", 1),
			paths: []string{"aa/a.ts", "bb/b.ts"},
		},
		{
			name: "one local name for two exports", body: show,
			left: "import { one as db } from 'pkg';\n", right: "import { two as db } from 'pkg';\n",
			paths: []string{"aa/a.ts", "bb/b.ts"},
		},
		{
			name: "Svelte named import from different folders", body: show,
			left: "import { db } from './fake';\n", right: "import { db } from './fake';\n",
			paths: []string{"aa/a.svelte", "bb/b.svelte"},
		},
		{
			name: "named import from one package", body: show,
			left: "import { db } from 'pkg';\n", right: "import { db } from 'pkg';\n",
			paths: []string{"aa/a.ts", "bb/b.ts"},
			want:  []string{"aa/a.ts:2", "bb/b.ts:2"},
		},
		{
			name: "relative path and project alias reach one file", body: show,
			left: "import db from './db.js';\n", right: "import db from '$lib/db';\n",
			paths: []string{"src/lib/a.ts", "src/routes/b.ts"},
			extra: map[string]string{"src/lib/db.ts": "export default 1;\n"},
			want:  []string{"src/lib/a.ts:2", "src/routes/b.ts:2"},
		},
		{
			name: "Python name from different modules", body: read,
			left: "from alpha.settings import load", right: "from beta.settings import load",
			paths: []string{"aa/a.py", "bb/b.py"},
		},
		{
			name: "Python name from different relative modules", body: read,
			left: "from .settings import load", right: "from .settings import load",
			paths: []string{"aa/a.py", "bb/b.py"},
		},
		{
			name: "Python alias of different modules", body: config,
			left: "import alpha.settings as conf", right: "import beta.settings as conf",
			paths: []string{"aa/a.py", "bb/b.py"},
		},
		{
			name: "Python import inside the func", body: lazy,
			paths: []string{"aa/a.py", "bb/b.py"},
		},
		{
			name: "Python import inside a try", body: read,
			left:  strings.Replace(guarded, "%s", "fast_a", 1),
			right: strings.Replace(guarded, "%s", "fast_b", 1),
			paths: []string{"aa/a.py", "bb/b.py"},
		},
		{
			name: "Python submodule imported beside another one", body: quoted,
			left: "import urllib.parse\nimport urllib.request", right: "import urllib.parse",
			paths: []string{"aa/a.py", "bb/b.py"},
			want:  []string{"aa/a.py:5", "bb/b.py:4"},
		},
		{
			name: "Python name from one module", body: read,
			left: "from alpha.settings import load", right: "from alpha.settings import load",
			paths: []string{"aa/a.py", "bb/b.py"},
			want:  []string{"aa/a.py:3", "bb/b.py:3"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			files := map[string]string{
				testCase.paths[0]: testCase.left + testCase.body,
				testCase.paths[1]: testCase.right + testCase.body,
			}
			for path, content := range files {
				if strings.HasSuffix(path, ".svelte") {
					files[path] = svelteScript(content)
				}
			}
			maps.Copy(files, testCase.extra)
			got := spotsFor(t, fixtureScript, files)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}
