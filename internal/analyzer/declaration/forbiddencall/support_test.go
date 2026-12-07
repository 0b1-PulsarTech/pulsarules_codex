package forbiddencall

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestAnalyze_TestSupportTreeIsAllowed(t *testing.T) {
	t.Parallel()

	files := map[string]string{
		"src/a.ts":             "setTimeout(f, 1);\n",
		"web/livetest/run.mjs": "setTimeout(f, 1);\n",
	}
	params := pass.ParamSet{paramCalls: []any{"setTimeout"}}
	want := []string{"src/a.ts:1"}
	if got := spotsOf(t, langfixture.Context(t, files), params); !slices.Equal(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
	params[paramAllowTests] = false
	want = []string{"src/a.ts:1", "web/livetest/run.mjs:1"}
	if got := spotsOf(t, langfixture.Context(t, files), params); !slices.Equal(got, want) {
		t.Fatalf("with tests: findings = %v, want %v", got, want)
	}
}
