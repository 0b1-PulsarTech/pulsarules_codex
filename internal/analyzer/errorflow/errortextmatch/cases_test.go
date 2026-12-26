package errortextmatch

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func wantFinding(path string, line int) finding.Finding {
	const (
		message = "error is matched by its message text"
		advice  = "match by kind (a sentinel, a type or a code), because the text can change"
	)
	return finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityWarning,
		Category:   finding.CatAST,
		File:       path,
		Line:       line,
		Message:    message,
		Suggestion: advice,
	}
}

func checkFindings(t *testing.T, hits []finding.Finding, path string, lines ...int) {
	t.Helper()

	want := make([]finding.Finding, 0, len(lines))
	for _, line := range lines {
		want = append(want, wantFinding(path, line))
	}
	slices.SortFunc(want, bySpot)
	got := slices.Clone(hits)
	slices.SortFunc(got, bySpot)
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %+v, want %+v", got, want)
	}
}

func bySpot(left, right finding.Finding) int {
	if left.File != right.File {
		return compareString(left.File, right.File)
	}
	return left.Line - right.Line
}

func compareString(left, right string) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}
