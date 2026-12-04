package clock

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name: "typescript test waits and clock field",
			files: map[string]string{
				"src/a.test.ts": "test('waits', async () => {\n" +
					"  await new Promise((resolve) => setTimeout(resolve, 100));\n" +
					"  await sleep(50);\n" +
					"});\n",
				"src/clock.ts": "export class Clocked {\n" +
					"  now: () => Date = () => new Date();\n" +
					"  constructor(private readonly clock: () => Date) {}\n" +
					"  span: () => number = () => 0;\n" +
					"}\n" +
					"export interface Seam {\n  now: () => Date;\n}\n",
			},
			want: []string{
				"src/a.test.ts:2", "src/a.test.ts:3", "src/clock.ts:2", "src/clock.ts:3",
				"src/clock.ts:7",
			},
		},
		{
			name: "typescript production scheduling and fake timers stay clean",
			files: map[string]string{
				"src/debounce.ts": "export function later(fn: () => void) {\n  setTimeout(fn, 10);\n}\n",
				"src/b.test.ts": "vi.useFakeTimers();\n" +
					"test('fake', async () => {\n  setTimeout(() => {}, 100);\n});\n",
			},
		},
		{
			name: "svelte script waits",
			files: map[string]string{
				"src/A.svelte": "<script lang=\"ts\">\n  async function load() {\n" +
					"    await sleep(5);\n  }\n</script>\n",
			},
			want: []string{"src/A.svelte:3"},
		},
		{
			name: "python sleeps and clock field",
			files: map[string]string{
				"app/wait.py": "import time\nimport asyncio\nfrom time import sleep\n\n" +
					"def run():\n    time.sleep(1)\n    sleep(2)\n\n" +
					"async def poll():\n    await asyncio.sleep(1)\n    await asyncio.sleep(0)\n",
				"app/clock.py": "from dataclasses import dataclass\nfrom datetime import datetime\n" +
					"from typing import Callable\n\n@dataclass\nclass Clocked:\n" +
					"    now: Callable[[], datetime]\n    span: Callable[[], float]\n",
			},
			want: []string{"app/clock.py:7", "app/wait.py:10", "app/wait.py:6", "app/wait.py:7"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := langfixture.Spots(NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}
