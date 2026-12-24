package jsrules

import "testing"

func TestRead_Biome(t *testing.T) {
	t.Parallel()

	const (
		rule     = "lint/suspicious/noDebugger"
		ruleOff  = `{"linter":{"rules":{"suspicious":{"noDebugger":"off"}}}}`
		groupOff = `{"linter":{"rules":{"suspicious":"off"}}}`
	)
	only := func(content string) map[string]string { return map[string]string{"biome.json": content} }
	runLookupCases(t, Biome, "web/src/a.ts", []lookupCase{
		{"rule off", only(ruleOff), rule, "biome.json"},
		{
			"rule off in options form",
			only(`{"linter":{"rules":{"suspicious":{"noDebugger":{"level":"off"}}}}}`),
			rule, "biome.json",
		},
		{"group off", only(groupOff), rule, "biome.json"},
		{"group directive with its group off", only(groupOff), "lint/suspicious", "biome.json"},
		{"group directive with one rule off", only(ruleOff), "lint/suspicious", ""},
		{"whole linter directive", only(groupOff), "lint", ""},
		{"format directive", only(groupOff), "format", ""},
		{"rule on", only(`{"linter":{"rules":{"suspicious":{"noDebugger":"error"}}}}`), rule, ""},
		{"other rule off", only(ruleOff), "lint/suspicious/noConsole", ""},
		{"no config", nil, rule, ""},
		{"unreadable config", only("{not json"), rule, ""},
		{"rules of another shape", only(`{"linter":{"rules":{"suspicious":1}}}`), rule, ""},
		{
			"jsonc config with comments",
			map[string]string{
				"biome.jsonc": "// house\n" + `{"linter":{"rules":{"suspicious":"off",},}}`,
			},
			rule,
			"biome.jsonc",
		},
		{
			"nearest config wins",
			map[string]string{"biome.json": ruleOff, "web/biome.json": "{}"},
			rule, "",
		},
		{
			"hidden config counts as nearest",
			map[string]string{"biome.json": ruleOff, "web/.biome.json": "{}"},
			rule, "",
		},
		{
			"extends the root, whose overrides may turn the rule on",
			map[string]string{
				"biome.json": `{"overrides":[{"includes":["**/test/**"],` +
					`"linter":{"rules":{"suspicious":{"noDebugger":"error"}}}}]}`,
				"web/biome.json": `{"root":false,"extends":"//",` +
					`"linter":{"rules":{"suspicious":{"noDebugger":"off"}}}}`,
			},
			rule, "",
		},
		{
			"extends a list of configs",
			only(`{"extends":["./base.json"],"linter":{"rules":{"suspicious":"off"}}}`),
			rule, "",
		},
		{
			"override turns the rule on",
			only(`{"linter":{"rules":{"suspicious":"off"}},"overrides":[{"includes":["**"],` +
				`"linter":{"rules":{"suspicious":{"noDebugger":"error"}}}}]}`),
			rule, "",
		},
		{
			"override turns the group on",
			only(`{"linter":{"rules":{"suspicious":{"noDebugger":"off"}}},` +
				`"overrides":[{"linter":{"rules":{"suspicious":"error"}}}]}`),
			rule, "",
		},
		{
			"override turns a preset on",
			only(`{"linter":{"rules":{"suspicious":"off"}},` +
				`"overrides":[{"linter":{"rules":{"recommended":true}}}]}`),
			rule, "",
		},
		{
			"override sets domains",
			only(`{"linter":{"rules":{"suspicious":"off"}},` +
				`"overrides":[{"linter":{"domains":{"test":"all"}}}]}`),
			rule, "",
		},
		{
			"override leaves the rule alone",
			only(`{"linter":{"rules":{"suspicious":"off"}},` +
				`"overrides":[{"linter":{"rules":{"style":"error"}}},{"formatter":{}},` +
				`{"linter":{"rules":{"suspicious":{"noDebugger":"off"}}}}]}`),
			rule, "biome.json",
		},
	})
}
