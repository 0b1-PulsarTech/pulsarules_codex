package housefunction

import (
	"os/exec"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type languageCase struct {
	name, changedPath, changedText string
	param                          pass.ParamSet
	want                           []string
}

type homeGroup struct {
	homePath, homeText string
	param              pass.ParamSet
	cases              []languageCase
}

func newCase(name, changedPath, changedText string, want ...string) languageCase {
	return languageCase{name, changedPath, changedText, nil, want}
}

func TestAnalyze_ReadsEveryLanguage(t *testing.T) {
	t.Parallel()

	groups := []homeGroup{jsGroup(), tsGroup(), pyGroup(), dartGroup(), goGroup()}
	for _, group := range groups {
		for _, testCase := range group.cases {
			t.Run(testCase.name, func(t *testing.T) {
				t.Parallel()
				files := map[string]string{
					group.homePath:       group.homeText,
					testCase.changedPath: testCase.changedText,
				}
				param := testCase.param
				if param == nil {
					param = group.param
				}
				runLanguageCase(t, testCase, files, param)
			})
		}
	}
}

func runLanguageCase(
	t *testing.T, testCase languageCase, files map[string]string, param pass.ParamSet,
) {
	t.Helper()
	if hasDart(files) {
		if _, err := exec.LookPath("dart"); err != nil {
			t.Skip("dart is not installed")
		}
	}
	got := spots(findingsOf(t, files, param))
	slices.Sort(got)
	if !slices.Equal(got, testCase.want) {
		t.Fatalf("findings = %v, want %v", got, testCase.want)
	}
}

func jsGroup() homeGroup {
	const (
		homePath = "web/test/harness/wait.mjs"
		homeText = "export function sleep(ms) {}\n" +
			"export const waitFor = (page, fn, arg) => " +
			"page.waitForFunction(fn, {}, arg);\n" +
			"export function until(condition, timeout = 5000) {}\n"
		changed = "src/app.mjs"
	)
	return homeGroup{homePath, homeText, singleHome(homePath), []languageCase{
		newCase("js closure", changed,
			"const waitFor = (page, fn, arg) => page.waitForFunction(fn, {}, arg);\n",
			changed+":1"),
		newCase("js closure nested", "src/nested.mjs",
			"async function main() {\n  const waitFor = "+
				"(page, fn, arg) => page.waitForFunction(fn, {}, arg);\n}\n",
			"src/nested.mjs:2"),
		newCase("js function declaration", "src/until.mjs",
			"async function until(condition, timeout = 5000) {}\n", "src/until.mjs:1"),
		newCase("js exported function in another module", "src/support.mjs",
			"export async function waitFor(page, predicate) {}\n", "src/support.mjs:1"),
		newCase("js import alias is silent", "src/import.mjs",
			"import { sleep as pause } from './harness/wait.mjs';\n"),
		newCase("js import is silent", "src/import.mjs",
			"import { waitFor } from './harness/wait.mjs';\n"),
		newCase("js another name is silent", "src/longer.mjs",
			"const waitForText = (page, text) => text;\n"),
		newCase("js object property is silent", "src/stub.mjs",
			"const stub = { waitFor: (predicate) => true };\n"),
		newCase("js class method is silent", "src/page.mjs",
			"class Page { waitFor() {} }\n"),
		newCase("js non function is silent", changed, "const waitFor = 3;\n"),
		newCase("test file counts", "web/test/spec/use.mjs",
			"const waitFor = () => {};\n", "web/test/spec/use.mjs:1"),
		newCase("html has no function facts", "src/index.html",
			"<script>function waitFor() {}</script>\n"),
	}}
}

func tsGroup() homeGroup {
	const (
		homePath = "src/lib/money.ts"
		homeText = "export function formatMoney(value: number): string " +
			"{ return String(value); }\n"
	)
	return homeGroup{homePath, homeText, singleHome(homePath), []languageCase{
		newCase("ts function", "src/format.ts",
			"function formatMoney(value: number) {}\n", "src/format.ts:1"),
		newCase("svelte function", "src/format.svelte",
			"<script lang=\"ts\">\nfunction formatMoney(value: number) {}\n</script>\n",
			"src/format.svelte:2"),
		newCase("svelte prop is silent", "src/prop.svelte",
			"<script lang=\"ts\">\n  let { formatMoney } = $props();\n</script>\n"),
	}}
}

func pyGroup() homeGroup {
	const (
		homePath = "tests/support/wait.py"
		homeText = "def sleep(seconds):\n    pass\n\ndef wait_for(page):\n    pass\n"
	)
	return homeGroup{homePath, homeText, singleHome(homePath), []languageCase{
		newCase("python function", "app/format.py",
			"def wait_for(page):\n    pass\n", "app/format.py:1"),
		newCase("python method and attribute are silent", "app/page.py",
			"class Page:\n    def wait_for(self):\n        self.wait_for = None\n"),
	}}
}

func dartGroup() homeGroup {
	const (
		homePath = "lib/src/money.dart"
		homeText = "String formatMoney(int cents) => '${cents} cents';\n"
	)
	return homeGroup{homePath, homeText, singleHome(homePath), []languageCase{
		newCase("dart function", "lib/src/format.dart",
			"String formatMoney(int cents) => '${cents}';\n", "lib/src/format.dart:1"),
		newCase("dart private name is silent", "lib/src/private.dart",
			"String _formatMoney(int cents) => '${cents}';\n"),
	}}
}

func goGroup() homeGroup {
	const (
		homePath = "internal/vcs/vcstest/vcstest.go"
		homeText = "package vcstest\n\nfunc Git(dir string) {}\n"
		changed  = "internal/app/app_test.go"
	)
	outside := newCase("outside files scope is silent", changed,
		"package app\n\nfunc Git(dir string) {}\n")
	outside.param = oneHome(homePath, map[string]any{
		"files": []any{"internal/other/**/*_test.go"},
	})
	return homeGroup{homePath, homeText, singleHome(homePath), []languageCase{
		newCase("go function in test", changed,
			"package app\n\nfunc Git(dir string) {}\n", changed+":3"),
		newCase("go different case is silent", changed,
			"package app\n\nfunc git(dir string) {}\n"),
		newCase("go method is silent", "internal/app/repo.go",
			"package app\n\ntype Repo struct{}\n\nfunc (repo Repo) Git() {}\n"),
		outside,
	}}
}
