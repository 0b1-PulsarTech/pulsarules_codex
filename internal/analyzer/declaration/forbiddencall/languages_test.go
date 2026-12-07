package forbiddencall

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func configured(ctx *pass.Context, params pass.ParamSet) *pass.Context {
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	return ctx
}

func spotsOf(t *testing.T, ctx *pass.Context, params pass.ParamSet) []string {
	t.Helper()

	return langfixture.Spots(NewAnalyzer().Analyze(configured(ctx, params)))
}

func TestAnalyze_ScriptAndPython(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"src/a.ts": "setTimeout(f, 1);\nwindow.setTimeout(f, 1);\nqueue.setTimeout(f, 1);\n" +
			"$effect.pre(() => {});\n",
		"src/b.svelte":     "<script>\n  $effect(() => {});\n  requestAnimationFrame(f);\n</script>\n",
		"src/c.js":         "setTimeout(f, 1);\n",
		"src/framework.ts": "setTimeout(f, 1);\n",
		"src/d.py":         "import time\ntime.sleep(1)\nsleep(2)\n",
		"src/a.test.ts":    "setTimeout(f, 1);\n",
	}
	params := pass.ParamSet{paramCalls: []any{
		map[string]any{"callee": "setTimeout", "allow": []any{"src/framework.ts"}},
		"$effect", "requestAnimationFrame", "time.sleep",
	}}
	want := []string{
		"src/a.ts:1", "src/a.ts:2", "src/a.ts:4", "src/b.svelte:2", "src/b.svelte:3",
		"src/c.js:1", "src/d.py:2",
	}
	if got := spotsOf(t, langfixture.Context(t, files), params); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
	params[paramAllowTests] = false
	withTests := slices.Concat(want, []string{"src/a.test.ts:1"})
	slices.Sort(withTests)
	if got := spotsOf(t, langfixture.Context(t, files), params); !slices.Equal(got, withTests) {
		t.Fatalf("with tests: findings = %v, want %v", got, withTests)
	}
}

func TestAnalyze_GlobalObjectsAreScriptOnly(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"src/a.py": "def run(self):\n    self.sleep(1)\n    sleep(2)\n",
		"src/b.ts": "self.sleep(1);\nsleep(2);\n",
	}
	params := pass.ParamSet{paramCalls: []any{"sleep"}}
	want := []string{"src/a.py:3", "src/b.ts:1", "src/b.ts:2"}
	if got := spotsOf(t, langfixture.Context(t, files), params); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Dart(t *testing.T) {
	t.Parallel()

	const source = "void main() {\n  Timer(d, f);\n  Timer.periodic(d, f);\n  other.run();\n}\n"
	ctx := dartfixture.Context(t, map[string]string{
		"lib/a.dart": source, "test/a_test.dart": source,
	})
	params := pass.ParamSet{paramCalls: []any{"Timer"}}
	want := []string{"lib/a.dart:2", "lib/a.dart:3"}
	if got := spotsOf(t, ctx, params); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}

func TestAnalyze_Inert(t *testing.T) {
	t.Parallel()

	ctx := langfixture.Context(t, map[string]string{"src/a.ts": "setTimeout(f, 1);\n"})
	if got := spotsOf(t, ctx, nil); len(got) != 0 {
		t.Fatalf("findings = %v, want none without entries", got)
	}
	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("findings = %v, want none without a cache", got)
	}
}
