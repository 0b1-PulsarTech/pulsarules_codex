package testmirror

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func polyParams() pass.ParamSet {
	return pass.ParamSet{"extensions": []any{".py", ".ts", ".tsx", ".js", ".svelte", ".dart"}}
}

func polyTest() fixture { return fixture{file: &syntax.File{}, isTest: true} }

func polyCase(name string, tree map[string]fixture, changed []string, want ...string) analyzeCase {
	return analyzeCase{name: name, tree: tree, changed: changed, params: polyParams(), want: want}
}

func TestAnalyze_PythonColocation(t *testing.T) {
	t.Parallel()

	logic := logicFixture()
	runCases(t, []analyzeCase{
		polyCase("source without a test",
			map[string]fixture{"acme/pkg/foo.py": logic}, []string{"acme/pkg/foo.py"},
			"acme/pkg/foo.py:1: no test at acme/pkg/foo_test.py"),
		polyCase("test beside the source",
			map[string]fixture{"pkg/foo.py": logic, "pkg/foo_test.py": polyTest()},
			[]string{"pkg/foo.py", "pkg/foo_test.py"}),
		polyCase("test in a tests tree does not cover",
			map[string]fixture{"pkg/foo.py": logic, "tests/test_foo.py": polyTest()},
			[]string{"pkg/foo.py"},
			"pkg/foo.py:1: no test at pkg/foo_test.py"),
		polyCase("test in a tests tree is reported",
			map[string]fixture{"tests/test_foo.py": polyTest()}, []string{"tests/test_foo.py"},
			"tests/test_foo.py:1: test in a separate tree, move it beside its source"),
		polyCase("test_ prefix beside the source is reported",
			map[string]fixture{"pkg/test_foo.py": polyTest()}, []string{"pkg/test_foo.py"},
			"pkg/test_foo.py:1: test_ prefix, name it pkg/foo_test.py"),
		polyCase("conftest and init are exempt as tests",
			map[string]fixture{"tests/conftest.py": polyTest(), "tests/__init__.py": polyTest()},
			[]string{"tests/conftest.py", "tests/__init__.py"}),
		polyCase("conftest and init are exempt as sources",
			map[string]fixture{"pkg/conftest.py": logic, "pkg/__init__.py": logic},
			[]string{"pkg/conftest.py", "pkg/__init__.py"}),
	})
}

func TestAnalyze_ScriptColocation(t *testing.T) {
	t.Parallel()

	logic := logicFixture()
	runCases(t, []analyzeCase{
		polyCase("ts source without a test",
			map[string]fixture{"src/foo.ts": logic}, []string{"src/foo.ts"},
			"src/foo.ts:1: no test at src/foo.test.ts"),
		polyCase("ts test beside the source",
			map[string]fixture{"src/foo.ts": logic, "src/foo.test.ts": polyTest()},
			[]string{"src/foo.ts"}),
		polyCase("a tsx test covers a ts source",
			map[string]fixture{"src/foo.ts": logic, "src/foo.test.tsx": polyTest()},
			[]string{"src/foo.ts"}),
		polyCase("svelte component test follows ts",
			map[string]fixture{"src/Card.svelte": logic, "src/Card.test.ts": polyTest()},
			[]string{"src/Card.svelte"}),
		polyCase("svelte component without a test",
			map[string]fixture{"src/Card.svelte": logic}, []string{"src/Card.svelte"},
			"src/Card.svelte:1: no test at src/Card.test.ts"),
		polyCase("js source without a test",
			map[string]fixture{"src/foo.js": logic}, []string{"src/foo.js"},
			"src/foo.js:1: no test at src/foo.test.js"),
		polyCase("declaration file is skipped",
			map[string]fixture{"src/types.d.ts": logic}, []string{"src/types.d.ts"}),
		polyCase("__tests__ tree is reported",
			map[string]fixture{"src/__tests__/foo.test.ts": polyTest()},
			[]string{"src/__tests__/foo.test.ts"},
			"src/__tests__/foo.test.ts:1: test in a separate tree, move it beside its source"),
		polyCase("tests tree is reported",
			map[string]fixture{"tests/e2e/foo.test.ts": polyTest()},
			[]string{"tests/e2e/foo.test.ts"},
			"tests/e2e/foo.test.ts:1: test in a separate tree, move it beside its source"),
		polyCase("test beside the source is clean",
			map[string]fixture{"src/foo.test.ts": polyTest()}, []string{"src/foo.test.ts"}),
	})
}

func TestAnalyze_DartKeepsItsTestTree(t *testing.T) {
	t.Parallel()

	runCases(t, []analyzeCase{
		polyCase("dart test tree is not a separate tree",
			map[string]fixture{"packages/p/test/a/b_test.dart": polyTest()},
			[]string{"packages/p/test/a/b_test.dart"}),
	})
}
