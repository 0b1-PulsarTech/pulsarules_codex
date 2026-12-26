package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptFix(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
		want   []int
	}{
		{
			name: "caught code conversion is silent",
			source: "function run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (String(e.code) === \"23505\") {}\n" +
				"  }\n}\n",
		},
		{
			name: "caught direct conversion is reported",
			source: "function run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (String(e) === \"not found\") {}\n" +
				"  }\n}\n",
			want: []int{3},
		},
		{
			name: "caught message chain is reported",
			source: "function run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (e.status.message === \"404\") {}\n" +
				"  }\n}\n",
			want: []int{3},
		},
		{
			name: "caught name hidden by arrow parameter is silent",
			source: "function run(items: any[]) {\n" +
				"  try { work(); } catch (e) {\n" +
				"    items.find((e) => e.message === \"x\");\n" +
				"  }\n}\n",
		},
		{
			name: "caught message outside arrow is reported",
			source: "function run() {\n" +
				"  try { work(); } catch (e) {\n" +
				"    if (e.message === \"x\") {}\n" +
				"  }\n}\n",
			want: []int{3},
		},
		{
			name: "branch reassignment reports both tests",
			source: "function run(error: any) {\n" +
				"  let m = error.message;\n" +
				"  if (m === \"404\") {\n" +
				"    m = \"gone\";\n" +
				"  } else if (m === \"401\") {\n" +
				"  }\n}\n",
			want: []int{3, 5},
		},
		{
			name: "ternary of the same source is reported",
			source: "function run(error: any) {\n" +
				"  if ((error instanceof Error ? error.message : String(error)) === \"not found\") {}\n" +
				"}\n",
			want: []int{2},
		},
		{
			name: "nullish blank literal is reported",
			source: "function run(error: any) {\n" +
				"  if ((error.message ?? \"\") === \"not found\") {}\n}\n",
			want: []int{2},
		},
		{
			name: "or same source is reported",
			source: "function run(error: any) {\n" +
				"  if ((error.message || String(error)) === \"not found\") {}\n}\n",
			want: []int{2},
		},
		{
			name: "or different source is silent",
			source: "function run(error: any, other: any) {\n" +
				"  if ((error.message || String(other)) === \"not found\") {}\n}\n",
		},
		{
			name: "std error names are silent",
			source: "function run(result: any) {\n" +
				"  if (result.stdErr.toString().includes(\"x\")) {}\n" +
				"  if (result.std_err.toString().includes(\"x\")) {}\n" +
				"  if (result.stderr.toString().includes(\"x\")) {}\n" +
				"  if (result.pingErr.toString().includes(\"x\")) {}\n" +
				"  if (result.runtime_error.toString().includes(\"x\")) {}\n" +
				"}\n",
			want: []int{5, 6},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := langfixture.Context(t, map[string]string{"src/a.ts": testCase.source})
			checkFindings(t, NewAnalyzer().Analyze(ctx), "src/a.ts", testCase.want...)
		})
	}
}
