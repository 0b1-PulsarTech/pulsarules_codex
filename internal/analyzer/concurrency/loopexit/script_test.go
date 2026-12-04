package loopexit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

func TestAnalyzeScriptLanguages(t *testing.T) {
	t.Parallel()

	const tsSource = "export class Poller {\n" +
		"  start() {\n" +
		"    this.timer = setInterval(() => this.tick(), 1000);\n" +
		"    const local = setInterval(tick, 10);\n" +
		"    window.addEventListener('resize', this.onResize);\n" +
		"    window.addEventListener('scroll', () => {});\n" +
		"    document.addEventListener('keydown', this.onKey);\n" +
		"    window.addEventListener('blur', this.onBlur, { once: true });\n" +
		"    window.addEventListener('focus', this.onFocus, { signal });\n" +
		"  }\n" +
		"  stop() {\n" +
		"    clearInterval(this.timer);\n" +
		"    window.removeEventListener('resize', this.onResize);\n" +
		"    window.removeEventListener('keydown', this.otherKey);\n" +
		"  }\n" +
		"}\n" +
		"export function mount() {\n" +
		"  const id = setInterval(tick, 5);\n" +
		"  return () => clearInterval(id);\n" +
		"}\n" +
		"export function arm(node: HTMLElement) {\n" +
		"  node.addEventListener('touchmove', () => {});\n" +
		"  let timer: number | undefined;\n" +
		"  const halt = () => clearInterval(timer ?? undefined);\n" +
		"  timer = setInterval(tick, 5);\n" +
		"  return halt;\n" +
		"}\n"
	const svelteSource = "<script lang=\"ts\">\n" +
		"  import { onDestroy } from 'svelte';\n" +
		"  const id = setInterval(tick, 1000);\n" +
		"  const other = setInterval(tick, 50);\n" +
		"  onDestroy(() => clearInterval(id));\n" +
		"</script>\n"
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "typescript class and function owners",
			files: map[string]string{"src/poll.ts": tsSource},
			want:  []string{"src/poll.ts:4", "src/poll.ts:6", "src/poll.ts:7"},
		},
		{
			name:  "svelte script owner",
			files: map[string]string{"src/Clock.svelte": svelteSource},
			want:  []string{"src/Clock.svelte:4"},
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

func TestAnalyzeBareSetInterval(t *testing.T) {
	t.Parallel()

	const tsSource = "export function boot() {\n" +
		"  setInterval(tick, 1000);\n" +
		"  window.setInterval(tick, 5);\n" +
		"  timers.push(setInterval(tick, 7));\n" +
		"  return setInterval(tick, 9);\n" +
		"}\n"
	const svelteSource = "<script lang=\"ts\">\n" +
		"  setInterval(tick, 1000);\n" +
		"</script>\n"
	testCases := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{
			name:  "typescript statement discards the handle",
			files: map[string]string{"src/boot.ts": tsSource},
			want:  []string{"src/boot.ts:2", "src/boot.ts:3"},
		},
		{
			name:  "svelte script statement discards the handle",
			files: map[string]string{"src/Tick.svelte": svelteSource},
			want:  []string{"src/Tick.svelte:2"},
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
