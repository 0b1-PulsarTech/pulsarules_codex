package jsrules

import "testing"

func TestRead_ESLintLegacy(t *testing.T) {
	t.Parallel()

	const (
		rule = "no-console"
		off  = `{"rules":{"no-console":"off"}}`
		on   = `{"rules":{"no-console":"error"}}`
	)
	root := func(content string) map[string]string {
		return map[string]string{".eslintrc.json": content}
	}
	runLookupCases(t, ESLint, "web/src/a.js", []lookupCase{
		{"rule off", root(off), rule, ".eslintrc.json"},
		{"rule zero", root(`{"rules":{"no-console":0}}`), rule, ".eslintrc.json"},
		{
			"rule off with options",
			root(`{"rules":{"no-console":["off",{"allow":[]}]}}`),
			rule, ".eslintrc.json",
		},
		{"rule on", root(on), rule, ""},
		{"other rule off", root(off), "eqeqeq", ""},
		{"no config", nil, rule, ""},
		{"unreadable config", root("rules: [unclosed"), rule, ""},
		{
			"yaml form of eslintrc",
			map[string]string{".eslintrc": "rules:\n  no-console: off\n"},
			rule, ".eslintrc",
		},
		{
			"parent decides a rule the child leaves alone",
			map[string]string{
				".eslintrc.json":     off,
				"web/.eslintrc.json": `{"rules":{"eqeqeq":"error"}}`,
			},
			rule, ".eslintrc.json",
		},
		{
			"child turns the rule on",
			map[string]string{".eslintrc.json": off, "web/.eslintrc.json": on},
			rule, "",
		},
		{
			"child extends something that may turn it on",
			map[string]string{
				".eslintrc.json":     off,
				"web/.eslintrc.json": `{"extends":"eslint:recommended"}`,
			},
			rule, "",
		},
		{
			"child is the root",
			map[string]string{".eslintrc.json": off, "web/.eslintrc.json": `{"root":true}`},
			rule, "",
		},
		{
			"nearer javascript config is not read",
			map[string]string{".eslintrc.json": off, "web/.eslintrc.js": "module.exports = {}"},
			rule, "",
		},
		{
			"nearer package.json config is not read",
			map[string]string{".eslintrc.json": off, "web/package.json": `{"eslintConfig":{}}`},
			rule, "",
		},
		{
			"package.json without a config",
			map[string]string{".eslintrc.json": off, "web/package.json": `{"name":"web"}`},
			rule, ".eslintrc.json",
		},
		{
			"override turns the rule on",
			root(`{"rules":{"no-console":"off"},` +
				`"overrides":[{"files":["*.js"],"rules":{"no-console":2}}]}`),
			rule, "",
		},
		{
			"override extends something",
			root(`{"rules":{"no-console":"off"},` +
				`"overrides":[{"files":["*.js"],"extends":["x"]}]}`),
			rule, "",
		},
	})
}

func TestRead_ESLintFlat(t *testing.T) {
	t.Parallel()

	const (
		rule = "no-console"
		off  = `export default [{ rules: { 'no-console': 'off' } }];`
	)
	flat := func(content string) map[string]string {
		return map[string]string{"eslint.config.js": content}
	}
	proven := func(name, content string) lookupCase {
		return lookupCase{name, flat(content), rule, "eslint.config.js"}
	}
	silent := func(name, content string) lookupCase {
		return lookupCase{name, flat(content), rule, ""}
	}
	runLookupCases(t, ESLint, "web/src/a.js", []lookupCase{
		proven("rule off", off),
		proven("rule zero with options", `export default [{ rules: { 'no-console': [0, {}] } }];`),
		{
			"commonjs config",
			map[string]string{
				"eslint.config.cjs": `'use strict';
module.exports = [{ rules: { 'no-console': 'off' } }];`,
			},
			rule, "eslint.config.cjs",
		},
		proven("define config with a named array", `import { defineConfig } from 'eslint/config';
const config = [{ rules: { 'no-console': 'off' } }];
export default defineConfig(config);`),
		proven("typescript-eslint helper", `import tseslint from 'typescript-eslint';
export default tseslint.config(...tseslint.configs.recommended, { rules: { 'no-console': 'off' } });`),
		proven("own rules after extends", `export default [
{ extends: [x], rules: { 'no-console': 'off' } }];`),
		proven("global ignores after the rule", `import { globalIgnores } from 'eslint/config';
export default [{ rules: { 'no-console': 'off' } }, globalIgnores(['dist'])];`),
		proven("scoped off after off", `export default [{ rules: { 'no-console': 'off' } },
{ files: ['a'], rules: { 'no-console': 'off' } }];`),
		silent("rule on", `export default [{ rules: { 'no-console': 'error' } }];`),
		silent("later entry turns it on", `export default [{ rules: { 'no-console': 'off' } },
{ rules: { 'no-console': 'warn' } }];`),
		silent("scoped entry turns it on", `export default [{ rules: { 'no-console': 'off' } },
{ files: ['a'], rules: { 'no-console': 'warn' } }];`),
		silent(
			"off only for some files",
			`export default [{ files: ['a'], rules: { 'no-console': 'off' } }];`,
		),
		proven("off beside keys that narrow nothing", `export default [{ name: 'x', plugins: {},
	settings: {}, language: 'js/js', languageOptions: {}, linterOptions: {}, processor: 'x',
	rules: { 'no-console': 'off' } }];`),
		silent("off only under a base path", `export default [{ rules: { 'no-console': 'error' } },
{ basePath: 'packages/cli', rules: { 'no-console': 'off' } }];`),
		silent(
			"off beside a key that may narrow the entry",
			`export default [{ someNewScope: 'x', rules: { 'no-console': 'off' } }];`,
		),
		silent("imported config after the rule", `import shared from 'x';
export default [{ rules: { 'no-console': 'off' } }, shared];`),
		silent(
			"spread after the rule",
			`export default [{ rules: { 'no-console': 'off' } }, ...shared.all];`,
		),
		silent("spread inside rules", `export default [{ rules: { 'no-console': 'off', ...x } }];`),
		silent(
			"spread inside the entry",
			`export default [{ ...x, rules: { 'no-console': 'off' } }];`,
		),
		silent(
			"rules held elsewhere",
			`export default [{ rules: { 'no-console': 'off' } }, { rules: x }];`,
		),
		silent("severity held elsewhere", `export default [{ rules: { 'no-console': level } }];`),
		silent("unknown helper", `export default wrap([{ rules: { 'no-console': 'off' } }]);`),
		silent("local helper named like the known one", `function defineConfig(x) { return [] }
export default defineConfig({ rules: { 'no-console': 'off' } });`),
		silent(
			"config changed after it was built",
			`const config = [{ rules: { 'no-console': 'off' } }];
config.push(other);
export default config;`,
		),
		silent("self referring name", `const config = [config];
export default config;`),
		silent("no export", `const config = [{ rules: { 'no-console': 'off' } }];`),
		silent("syntax error", `export default [{`),
		{"no config", nil, rule, ""},
		{"typescript config is not read", map[string]string{"eslint.config.ts": off}, rule, ""},
		{
			"flat config hides eslintrc",
			map[string]string{
				"eslint.config.js": `export default [];`,
				".eslintrc.json":   `{"rules":{"no-console":"off"}}`,
			},
			rule, "",
		},
	})
}
