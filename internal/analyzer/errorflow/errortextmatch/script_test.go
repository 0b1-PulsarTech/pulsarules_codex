package errortextmatch

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type scriptVariant struct {
	name, path, prefix string
	offset             int
}

func scriptVariants() []scriptVariant {
	return []scriptVariant{
		{
			name:   "typescript",
			path:   "src/a.ts",
			prefix: "function run(error: any, result: any, password: string, other: any) {\n",
			offset: 1,
		},
		{
			name:   "javascript",
			path:   "src/a.js",
			prefix: "function run(error, result, password, other) {\n",
			offset: 1,
		},
		{
			name:   "svelte",
			path:   "src/A.svelte",
			prefix: "<script lang=\"ts\">\nfunction run(error: any, result: any, password: string, other: any) {\n",
			offset: 2,
		},
	}
}

func TestAnalyzeScriptFamily(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []int
	}{
		{
			name: "message equality",
			body: "  if (error.message === \"not found\") {}",
			want: []int{1},
		},
		{
			name: "optional, literal left, chain, String and toString",
			body: "  if (\"missing\" !== error?.message) {}\n" +
				"  if (result.error.message === \"not found\") {}\n" +
				"  if (String(error) === \"gone\") {}\n" +
				"  if (error.toString() === \"other\") {}",
			want: []int{1, 2, 3, 4},
		},
		{
			name: "includes, startsWith and endsWith",
			body: "  if (error.message.includes(\"missing\")) {}\n" +
				"  if (error.message.startsWith(\"prefix\")) {}\n" +
				"  if (error.message.endsWith(\"suffix\")) {}",
			want: []int{1, 2, 3},
		},
		{
			name: "switch over message",
			body: "  switch (error.message) {\n" +
				"    case \"not found\":\n      break;\n" +
				"    case \"missing\":\n      break;\n  }",
			want: []int{1},
		},
		{
			name: "local alias",
			body: "  const text = error.message;\n  if (text === \"not found\") {}",
			want: []int{2},
		},
		{
			name: "caught parameter is reported",
			body: "  try { work(); } catch (problem) {\n" +
				"    if (String(problem) === \"not found\") {}\n  }",
			want: []int{2},
		},
		{
			name: "const known text",
			body: "  const KIND = \"not found\";\n  if (error.message === KIND) {}",
			want: []int{2},
		},
		{
			name: "mirror, terror, event and reply are silent",
			body: "  if (mirror.message === \"not found\") {}\n" +
				"  if (terror.message === \"not found\") {}\n" +
				"  if (event === \"not found\") {}\n" +
				"  if (reply.message === \"not found\") {}",
		},
		{
			name: "password, blank, competing text and template are silent",
			body: "  if (error.message === password) {}\n" +
				"  if (error.message === \"\") {}\n" +
				"  if (error.message === other.message) {}\n" +
				"  if (error.message.includes(password)) {}\n" +
				"  if (error.message.includes(`a${password}b`)) {}",
		},
		{
			name: "regexp and replace are silent",
			body: "  if (/x/.test(error.message)) {}\n" +
				"  error.message.replace(\"a\", \"b\");",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			for _, variant := range scriptVariants() {
				source := variant.prefix + testCase.body + "\n}\n"
				if variant.name == "svelte" {
					source += "</script>\n"
				}
				ctx := langfixture.Context(t, map[string]string{variant.path: source})
				hits := NewAnalyzer().Analyze(ctx)
				lines := make([]int, len(testCase.want))
				for idx, rel := range testCase.want {
					lines[idx] = variant.offset + rel
				}
				checkFindings(t, hits, variant.path, lines...)
			}
		})
	}
}
