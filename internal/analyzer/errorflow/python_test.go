package errorflow

import (
	"slices"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/scriptfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyzePython(t *testing.T) {
	t.Parallel()

	const text = "def run():\n    raise ValueError('x')\n" +
		"def tagged():\n    # panic: invariant\n    raise RuntimeError('y')\n" +
		"def wrap():\n    try:\n        run()\n    except ValueError:\n        raise\n" +
		"def plain():\n    return 1\n"
	ctx := scriptfixture.Context(t, map[string]string{"app/a.py": text})
	contents := fstest.MapFS{"app/a.py": &fstest.MapFile{Data: []byte(text)}}
	ctx.Sources = source.NewFSProvider(contents, "", source.SkipSet{})
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: pass.ParamSet{"edges": []any{}}},
	}}
	got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
	want := []string{"app/a.py:10", "app/a.py:2", "app/a.py:9"}
	if !slices.Equal(got, want) {
		t.Fatalf("spots = %v, want %v", got, want)
	}
}
