package jsrules

import "testing"

func TestRead_Svelte(t *testing.T) {
	t.Parallel()

	const rule = "a11y_autofocus"
	conf := func(content string) map[string]string {
		return map[string]string{"svelte.config.js": content}
	}
	filter := func(function string) map[string]string {
		return conf("export default { compilerOptions: { warningFilter: " + function + " } };")
	}
	proven := func(name string, files map[string]string) lookupCase {
		return lookupCase{name, files, rule, "svelte.config.js"}
	}
	silent := func(name string, files map[string]string) lookupCase {
		return lookupCase{name, files, rule, ""}
	}
	runLookupCases(t, Svelte, "web/src/A.svelte", []lookupCase{
		proven("filter drops the code", filter(`(w) => w.code !== 'a11y_autofocus'`)),
		proven("filter drops a prefix", filter(`w => !w.code.startsWith('a11y')`)),
		proven("filter drops a list", filter(`(w) => !['x', 'a11y_autofocus'].includes(w.code)`)),
		proven("filter drops one of a conjunction", filter(
			`(w) => !w.filename?.includes('node_modules') && w.code != 'a11y_autofocus'`,
		)),
		proven("filter destructures the code", filter(`({ code }) => code !== 'a11y_autofocus'`)),
		proven("filter with early returns", filter(`function (w) {
  if (w.code === 'a11y_autofocus' || w.code === 'b_c') return false;
  return true;
}`)),
		proven(
			"filter as a method with a named set",
			conf(`const ignored = new Set(['a11y_autofocus']);
const config = { compilerOptions: { warningFilter(w) { return !ignored.has(w.code); } } };
export default config;`),
		),
		silent("filter keeps the code", filter(`(w) => w.code !== 'a11y_missing_attribute'`)),
		silent("filter drops it only sometimes", filter(`(w) => w.code !== 'a11y_autofocus' || x`)),
		silent("filter keeps it after an early true", filter(`(w) => {
  if (x) return true;
  return w.code !== 'a11y_autofocus';
}`)),
		silent("old code spelling in the filter", filter(`(w) => w.code !== 'a11y-autofocus'`)),
		silent("filter imported", conf(`import f from 'x';
export default { compilerOptions: { warningFilter: f } };`)),
		silent("spread may replace the options", conf(`export default {
  compilerOptions: { warningFilter: (w) => w.code !== 'a11y_autofocus' }, ...base };`)),
		silent("onwarn alone, which svelte-check ignores", conf(`export default {
  onwarn(w, next) { if (w.code === 'a11y_autofocus') return; next(w); } };`)),
		silent("plugin onwarn alone", conf(`export default { vitePlugin: {
  onwarn: (w, next) => { if (w.code === 'a11y_autofocus') return; next(w); } } };`)),
		silent("no filter", conf(`export default { compilerOptions: {} };`)),
		silent("config changed after it was built", conf(`const config = {};
config.compilerOptions = {};
export default config;`)),
		silent("syntax error", conf(`export default {`)),
		silent("no config", nil),
		silent(
			"typescript config is not read",
			map[string]string{"svelte.config.ts": "export default {}"},
		),
		{
			"hyphen code in the directive",
			filter(`(w) => w.code !== 'a11y_autofocus'`),
			"a11y-autofocus",
			"svelte.config.js",
		},
	})
}
