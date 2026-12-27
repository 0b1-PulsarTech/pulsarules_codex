package samesides

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type scriptVariant struct {
	name, path, prefix, suffix string
	base                       int
}

func scriptVariants() []scriptVariant {
	return []scriptVariant{
		{
			name: "typescript", path: "src/a.ts",
			prefix: "function run(user: any, other: any, range: any, name: string, " +
				"row: any, t: any, items: any, value: any, low: any) {\n",
			suffix: "}\n", base: 1,
		},
		{
			name: "javascript", path: "src/a.js",
			prefix: "function run(user, other, range, name, row, t, items, value, low) {\n",
			suffix: "}\n", base: 1,
		},
	}
}

type scriptWant struct {
	line   int
	assign bool
	op     string
	text   string
}

func wantScriptFindings(t *testing.T, path string, base int, wants []scriptWant) []finding.Finding {
	t.Helper()

	out := make([]finding.Finding, 0, len(wants))
	for _, want := range wants {
		line := base + want.line
		if want.assign {
			out = append(out, assignFinding(path, line, want.text))
			continue
		}
		out = append(out, compareFinding(path, line, want.op, want.text))
	}
	return out
}

func TestAnalyzeScript(t *testing.T) {
	t.Parallel()

	type scriptCase struct {
		name  string
		body  string
		wants []scriptWant
	}
	testCases := []scriptCase{
		{
			name:  "property equality",
			body:  "  user.id === user.id;",
			wants: []scriptWant{{line: 1, op: "===", text: "user.id"}},
		},
		{
			name:  "this inequality",
			body:  "  this.line !== this.line;",
			wants: []scriptWant{{line: 1, op: "!==", text: "this.line"}},
		},
		{
			name:  "parenthesized left side",
			body:  "  (user.id) === user.id;",
			wants: []scriptWant{{line: 1, op: "===", text: "user.id"}},
		},
		{
			name:  "order comparison",
			body:  "  range.end <= range.end;",
			wants: []scriptWant{{line: 1, op: "<=", text: "range.end"}},
		},
		{
			name:  "assignment to parameter",
			body:  "  name = name;",
			wants: []scriptWant{{line: 1, assign: true, text: "name"}},
		},
		{
			name: "later line",
			body: "  name = name;\n  user.id === user.id;",
			wants: []scriptWant{
				{line: 1, assign: true, text: "name"},
				{line: 2, op: "===", text: "user.id"},
			},
		},
		{name: "different sides", body: "  user.id === other.id;"},
		{
			name: "bare names are NaN checks",
			body: "  value !== value;\n  value === value;\n  low >= low;",
		},
		{
			name: "calls",
			body: "  next() === next();\n  user.name() === user.name();",
		},
		{
			name: "indexes",
			body: "  row[0] === row[0];\n  t[\" \"] > t[\"\"];",
		},
		{name: "literals", body: "  1 === 1;"},
		{
			name: "property assignments",
			body: "  location.href = location.href;\n  item.tabIndex = item.tabIndex;",
		},
		{
			name: "defaults and objects",
			body: "  function call(name = name) {}\n  const obj = { name: name };\n" +
				"  [name = name] = row;",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, variant := range scriptVariants() {
				source := variant.prefix + testCase.body + "\n" + variant.suffix
				ctx := langfixture.Context(t, map[string]string{variant.path: source})
				hits := NewAnalyzer().Analyze(ctx)
				want := wantScriptFindings(t, variant.path, variant.base, testCase.wants)
				checkFindings(t, hits, want)
			}
		})
	}
}

func TestAnalyzeScriptNarrowing(t *testing.T) {
	t.Parallel()

	const source = "function run(name: string) {\n" +
		"  name = name!;\n" +
		"  name = name as string;\n" +
		"}\n"
	ctx := langfixture.Context(t, map[string]string{"src/a.ts": source})
	checkFindings(t, NewAnalyzer().Analyze(ctx), nil)
}

func TestAnalyzeSvelte(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []finding.Finding
	}{
		{
			name: "property comparison warns",
			source: "<script>\n" +
				"  user.id === user.id;\n" +
				"  name = name;\n" +
				"</script>\n",
			want: []finding.Finding{compareFinding("src/A.svelte", 2, "===", "user.id")},
		},
		{
			name:   "assignment inside function calms",
			source: "<script>\n  function reset() { items = items; }\n</script>\n",
		},
		{
			name:   "assignment outside function calms",
			source: "<script>\n  items = items;\n</script>\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"src/A.svelte": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), testCase.want)
		})
	}
}
