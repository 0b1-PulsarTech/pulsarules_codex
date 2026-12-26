package tssyntax

import (
	"reflect"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type numberCase struct {
	name string
	path string
	text string
	want []syntax.Number
}

func TestSummarizeNumbers(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(scriptNumberCases(), markupNumberCases(), attributeNumberCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeText(t, syntax.Source{Path: testCase.path}, testCase.text)
			if !slices.Equal(got.Numbers, testCase.want) {
				t.Fatalf("numbers = %+v, want %+v (parse error %q)",
					got.Numbers, testCase.want, got.ParseError)
			}
		})
	}
}

func scriptNumberCases() []numberCase {
	return []numberCase{
		{
			name: "literal in typescript logic",
			path: "a.ts",
			text: "export const wait = (fn: () => void) => setTimeout(fn, 250);\n",
			want: []syntax.Number{{Value: "250", Line: 1}},
		},
		{
			name: "upper case constant names its literal",
			path: "a.ts",
			text: "const WAIT_MS = 250;\nexport const LIMITS = { low: 5, high: 9 };\n",
		},
		{
			name: "lower case constant does not",
			path: "a.ts",
			text: "function g() { const wait = 250; }\n",
			want: []syntax.Number{{Value: "250", Line: 1}},
		},
		{
			name: "let with an upper case name is not a constant",
			path: "a.ts",
			text: "function g() { let WAIT = 250; }\n",
			want: []syntax.Number{{Value: "250", Line: 1}},
		},
		{
			name: "module level literals are outside any function body",
			path: "a.ts",
			text: "const wait = 250;\nlet n = 4;\nconst codes = { a: 3 } as const;\nf(7);\n",
		},
		{
			name: "hex and separators keep their spelling",
			path: "a.ts",
			text: "function g() { f(0xFF, 1_000); }\n",
			want: []syntax.Number{{Value: "0xFF", Line: 1}, {Value: "1_000", Line: 1}},
		},
		{
			name: "numeric literal type is not a value",
			path: "a.ts",
			text: "type Port = 8080;\nlet mode: 3 | 4;\n",
		},
		{
			name: "number inside a template substitution",
			path: "a.ts",
			text: "function g() { return `n${count * 3}`; }\n",
			want: []syntax.Number{{Value: "3", Line: 1}},
		},
		{
			name: "string and comment digits are not numbers",
			path: "a.ts",
			text: "// 42\nconst text = 'a 7 b'; /* 9 */\n",
		},
		{
			name: "component script",
			path: "A.svelte",
			text: "<script lang=\"ts\">\n\tfunction g() { f(250); }\n</script>\n",
			want: []syntax.Number{{Value: "250", Line: 2}},
		},
		{
			name: "component script top level is not a function body",
			path: "A.svelte",
			text: "<script lang=\"ts\">\n\tconst wait = 250;\n\tsetTimeout(f, 300);\n</script>\n",
		},
		{
			name: "component style is not read",
			path: "A.svelte",
			text: "<style>\n\t.a {\n\t\tz-index: 2;\n\t}\n</style>\n",
		},
	}
}

func markupNumberCases() []numberCase {
	return []numberCase{
		{
			name: "markup attribute expression",
			path: "A.svelte",
			text: "<input maxlength={64} />\n",
			want: []syntax.Number{{Value: "64", Line: 1}},
		},
		{
			name: "markup ternary",
			path: "A.svelte",
			text: "<Dialog boxWidth={count !== 0 ? 440 : 400} />\n",
			want: []syntax.Number{
				{Value: "0", Line: 1},
				{Value: "440", Line: 1},
				{Value: "400", Line: 1},
			},
		},
		{
			name: "multi-line markup expression keeps its line",
			path: "A.svelte",
			text: "<Dialog\n\tboxWidth={count\n\t\t? 440\n\t\t: width} />\n",
			want: []syntax.Number{{Value: "440", Line: 3}},
		},
		{
			name: "each block header",
			path: "A.svelte",
			text: "{#each Array(5) as row}\n\t<p>{row}</p>\n{/each}\n",
			want: []syntax.Number{{Value: "5", Line: 1}},
		},
		{
			name: "if and else if headers",
			path: "A.svelte",
			text: "{#if items.length > 1}\n\t<p>{items[0]}</p>\n{:else if size > 7}\n{/if}\n",
			want: []syntax.Number{
				{Value: "1", Line: 1},
				{Value: "0", Line: 2},
				{Value: "7", Line: 3},
			},
		},
		{
			name: "const tag",
			path: "A.svelte",
			text: "{@const area = width * 3}\n",
			want: []syntax.Number{{Value: "3", Line: 1}},
		},
		{
			name: "number in markup text is not an expression",
			path: "A.svelte",
			text: "<p>&#8203;</p>\n<p>{label} 2</p>\n",
		},
		{
			name: "markup after a style block is still read",
			path: "A.svelte",
			text: "<style>\n\t.a {\n\t\tz-index: 2;\n\t}\n</style>\n<input maxlength={64} />\n",
			want: []syntax.Number{{Value: "64", Line: 6}},
		},
	}
}

func attributeNumberCases() []numberCase {
	return []numberCase{
		{
			name: "quoted attribute number",
			path: "A.svelte",
			text: "<input type=\"number\" min=\"5\" />\n",
			want: []syntax.Number{{Value: "5", Line: 1, Attr: "min"}},
		},
		{
			name: "expression inside a quoted attribute",
			path: "A.svelte",
			text: "<span style:width=\"{share * 100}%\"></span>\n",
			want: []syntax.Number{{Value: "100", Line: 1, Attr: "style:width"}},
		},
		{
			name: "multi-line quoted attribute keeps its line",
			path: "A.svelte",
			text: "<p\n\tstyle=\"color: red;\n\t\tz-index: 2\"\n></p>\n",
			want: []syntax.Number{{Value: "2", Line: 3, Attr: "style"}},
		},
		{
			name: "attribute names keep their case",
			path: "A.svelte",
			text: "<svg viewBox=\"0 0 74 120\"></svg>\n",
			want: []syntax.Number{
				{Value: "0", Line: 1, Attr: "viewBox"},
				{Value: "0", Line: 1, Attr: "viewBox"},
				{Value: "74", Line: 1, Attr: "viewBox"},
				{Value: "120", Line: 1, Attr: "viewBox"},
			},
		},
		{
			name: "css length unit is not part of the number",
			path: "A.svelte",
			text: "<Textarea maxHeight=\"24em\" />\n",
			want: []syntax.Number{{Value: "24", Line: 1, Attr: "maxHeight"}},
		},
		{
			name: "digit inside a word is not a number",
			path: "A.svelte",
			text: "<stop stop-color=\"var(--tectek-mountain-far-2)\" class=\"h2\" />\n",
		},
		{
			name: "unquoted attribute value is not read",
			path: "A.svelte",
			text: "<input min=5 />\n",
		},
		{
			name: "quoted attribute in a markup comment is not read",
			path: "A.svelte",
			text: "<!-- <input min=\"5\" /> -->\n<p>{label}</p>\n",
		},
		{
			name: "quoted attribute inside an expression string is not an attribute",
			path: "A.svelte",
			text: "<p>{open ? 'rows=\"6\"' : ''}</p>\n",
		},
	}
}

func TestSummarize_SvelteMarkup(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.MarkupNode
	}{
		{
			name: "element with attributes and style declaration",
			text: "<p class=\"warn\" role=\"alert\">x</p>\n<style>\n.options {\n" +
				"  box-shadow: var(--tectek-shadow-overlay);\n}\n</style>\n",
			want: []syntax.MarkupNode{
				{
					Kind: syntax.MarkupElement, Name: "p", Line: 1,
					Attrs: []syntax.MarkupAttr{
						{Name: "class", Value: "warn"},
						{Name: "role", Value: "alert"},
					},
				},
				{
					Kind: syntax.MarkupStyle, Name: "box-shadow",
					Value: "var(--tectek-shadow-overlay)", Line: 4,
				},
			},
		},
		{
			name: "script, comment and dynamic attributes",
			text: "<script>const raw = '<p role=\"alert\">'</script>\n<!-- <p role=\"alert\"> -->\n" +
				"{#if ok}<p class=\"card {tone}\" role={role}></p>{/if}\n",
			want: []syntax.MarkupNode{
				{
					Kind: syntax.MarkupElement, Name: "p", Line: 3,
					Attrs: []syntax.MarkupAttr{
						{Name: "class", Value: "card {tone}", Dynamic: true},
						{Name: "role", Dynamic: true},
					},
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := summarizeText(t, syntax.Source{Path: "src/App.svelte"}, testCase.text)
			if !reflect.DeepEqual(got.Markup, testCase.want) {
				t.Fatalf("Markup = %+v, want %+v", got.Markup, testCase.want)
			}
		})
	}
}
