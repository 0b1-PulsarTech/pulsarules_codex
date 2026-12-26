package messageshape

import (
	"fmt"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

const (
	wantCapital     = "error message starts with a capital"
	wantPunctuation = "error message ends with punctuation"
	wantBoth        = "error message starts with a capital and ends with punctuation"
)

type shapeCase struct {
	name string
	call string
	want string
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
