package loopexit

import (
	"slices"
	"strconv"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
)

type scriptRootCase struct {
	name  string
	files map[string]string
	want  []string
}

func scriptPositionCases() []scriptRootCase {
	return []scriptRootCase{
		{
			name: "callbacks and blank parameters are dictated by their type",
			files: map[string]string{
				"src/cb.ts": "run((id: string, signal: AbortSignal) => id);\n" +
					"run(function (id: string, signal: AbortSignal) {});\n" +
					"export function blank(id: string, _: AbortSignal) {}\n",
			},
		},
		{
			name: "signal after another parameter is flagged in every function form",
			files: map[string]string{
				"src/load.ts": "export function load(id: string, signal: AbortSignal) {}\n" +
					"export function first(signal: AbortSignal, id: string) {}\n" +
					"export const arrow = (count: number, signal: AbortSignal | undefined) => count;\n" +
					"export class Repo {\n  run(count: number, signal: AbortSignal) {}\n}\n" +
					"export function plain(left: string, right: number) {}\n" +
					"export function unrelated(left: string, signalName: string) {}\n",
			},
			want: []string{
				"position:src/load.ts:1", "position:src/load.ts:3", "position:src/load.ts:5",
			},
		},
		{
			name: "an optional or defaulted trailing signal is clean",
			files: map[string]string{
				"src/opt.ts": "export function opt(id: string, signal?: AbortSignal) {}\n" +
					"export function dflt(id: string, signal: AbortSignal | undefined = undefined) {}\n" +
					"export class Repo {\n  run(id: string, signal?: AbortSignal) {}\n}\n" +
					"export interface Api {\n  load(id: string, signal?: AbortSignal): void;\n}\n",
			},
		},
		{
			name: "a required signal in an interface method is judged",
			files: map[string]string{
				"src/api.ts": "export interface Api {\n  load(id: string, signal: AbortSignal): void;\n}\n",
			},
			want: []string{"position:src/api.ts:2"},
		},
		{
			name: "this parameter does not shift the position",
			files: map[string]string{
				"src/this.ts": "export function run(this: Repo, signal: AbortSignal) {}\n",
			},
		},
		{
			name: "svelte script signal not first",
			files: map[string]string{"src/Load.svelte": "<script lang=\"ts\">\n" +
				"  function load(id: string, signal: AbortSignal) {}\n</script>\n"},
			want: []string{"position:src/Load.svelte:2"},
		},
	}
}

func scriptFreshCases() []scriptRootCase {
	return []scriptRootCase{
		{
			name: "fresh controller and timeout under a signal parameter are flagged",
			files: map[string]string{
				"src/fresh.ts": "export function run(signal: AbortSignal) {\n" +
					"  const ctrl = new AbortController();\n" +
					"  const stop = AbortSignal.timeout(100);\n" +
					"  return [ctrl, stop];\n}\n",
			},
			want: []string{"fresh-root:src/fresh.ts:2", "fresh-root:src/fresh.ts:3"},
		},
		{
			name: "chained through any or an abort listener is clean",
			files: map[string]string{
				"src/chain.ts": "export function viaListener(signal: AbortSignal) {\n" +
					"  const ctrl = new AbortController();\n" +
					"  signal.addEventListener('abort', () => ctrl.abort());\n" +
					"  return ctrl;\n}\n" +
					"export function viaAny(signal: AbortSignal) {\n" +
					"  return AbortSignal.any([signal, AbortSignal.timeout(100)]);\n}\n",
			},
		},
		{
			name: "no signal in scope is a legitimate root",
			files: map[string]string{"src/root.ts": "export function boot() {\n" +
				"  const ctrl = new AbortController();\n" +
				"  return [ctrl, AbortSignal.timeout(5)];\n}\n"},
		},
		{
			name: "closure inherits the enclosing signal and the detach tag excuses",
			files: map[string]string{
				"src/closure.ts": "export function run(signal: AbortSignal) {\n" +
					"  return () => new AbortController();\n}\n" +
					"export function detached(signal: AbortSignal) {\n" +
					"  // detach: owned background work\n" +
					"  const ctrl = new AbortController();\n" +
					"  const stop = AbortSignal.timeout(9); // detach: bounded shutdown\n" +
					"  return [ctrl, stop];\n}\n",
			},
			want: []string{"fresh-root:src/closure.ts:2"},
		},
		{
			name: "svelte script fresh controller",
			files: map[string]string{"src/Fetch.svelte": "<script lang=\"ts\">\n" +
				"  async function run(signal: AbortSignal) {\n" +
				"    const ctrl = new AbortController();\n    return ctrl;\n  }\n</script>\n"},
			want: []string{"fresh-root:src/Fetch.svelte:3"},
		},
		{
			name: "python has no context concept",
			files: map[string]string{"src/job.py": "import asyncio\n\n" +
				"async def run(name, signal):\n    return asyncio.Event()\n"},
		},
	}
}

func TestAnalyzeScriptContextRoots(t *testing.T) {
	t.Parallel()

	testCases := append(scriptPositionCases(), scriptFreshCases()...)
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			var got []string
			for _, hit := range NewAnalyzer().Analyze(langfixture.Context(t, testCase.files)) {
				if kind, ok := rootKind(hit); ok {
					got = append(got, kind+":"+hit.File+":"+strconv.Itoa(hit.Line))
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

func rootKind(hit finding.Finding) (string, bool) {
	switch hit.AnalyzerID {
	case ID + "/position":
		return "position", true
	case ID + "/fresh-root":
		return "fresh-root", true
	}
	return "", false
}
