package complexity

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCheckFile_SizesNameTheMethodAndItsType(t *testing.T) {
	t.Parallel()

	th := thresholds{
		maxComplexity: 1, maxFuncLines: 1, maxParams: 1, warnReporter: NewAnalyzer().warnReporter,
	}
	fn := syntax.Function{
		Name: "Run", Class: "Second", BodyStart: 1, BodyEnd: 3, Complexity: 4, Params: 5,
	}
	want := []finding.Size{
		{Of: "complexity of Second.Run", Value: 4},
		{Of: "lines of Second.Run", Value: 3},
		{Of: "parameters of Second.Run", Value: 5},
	}
	hits := th.checkFunction(pass.FileChange{Path: "a.go"}, fn)
	got := make([]finding.Size, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.Size)
	}
	if !slices.Equal(got, want) {
		t.Errorf("sizes = %+v, want %+v", got, want)
	}
}
