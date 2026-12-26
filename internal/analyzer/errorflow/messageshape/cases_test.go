package messageshape

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	wantCapital     = "error message starts with a capital"
	wantPunctuation = "error message ends with punctuation"
	wantBoth        = "error message starts with a capital and ends with punctuation"
)

type shapeCase struct {
	name   string
	call   string
	want   string
	params pass.ParamSet
}

func properNames(names ...string) pass.ParamSet {
	values := make([]any, len(names))
	for idx, name := range names {
		values[idx] = name
	}
	return pass.ParamSet{"proper_names": values}
}

func withParams(ctx *pass.Context, params pass.ParamSet) *pass.Context {
	if len(params) == 0 {
		return ctx
	}
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: params},
	}}
	return ctx
}

func checkShape(
	t *testing.T,
	hits []finding.Finding,
	path string,
	wantLine int,
	wantMessage string,
) {
	t.Helper()
	if wantMessage == "" {
		if len(hits) != 0 {
			t.Fatalf("findings = %+v, want none", hits)
		}
		return
	}
	if len(hits) != 1 {
		t.Fatalf("findings = %+v, want one", hits)
	}
	const wantSuggestion = "write it in lower case with no final punctuation, so it reads well inside another message"
	want := finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityWarning,
		Category:   finding.CatAST,
		File:       path,
		Line:       wantLine,
		Message:    wantMessage,
		Suggestion: wantSuggestion,
	}
	if got := hits[0]; got != want {
		t.Fatalf("finding = %+v, want %+v", got, want)
	}
}

func spotList(hits []finding.Finding) []string {
	spots := make([]string, 0, len(hits))
	for _, hit := range hits {
		spots = append(spots, fmt.Sprintf("%s:%d: %s", hit.File, hit.Line, hit.Message))
	}
	slices.Sort(spots)
	return spots
}
