package samesides

import (
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestMain(m *testing.M) {
	vcstest.Scrub()
	if tssyntax.RunChild(os.Args, os.Exit) || treesyntax.RunChild(os.Args, os.Exit) {
		return
	}
	os.Exit(m.Run())
}

func compareFinding(path string, line int, op, text string) finding.Finding {
	return finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityWarning,
		Category:   finding.CatAST,
		File:       path,
		Line:       line,
		Message:    fmt.Sprintf("both sides of %s are %s", op, text),
		Suggestion: "compare with the other value, or use an isNaN check",
	}
}

func assignFinding(path string, line int, text string) finding.Finding {
	return finding.Finding{
		AnalyzerID: ID,
		Severity:   finding.SeverityWarning,
		Category:   finding.CatAST,
		File:       path,
		Line:       line,
		Message:    fmt.Sprintf("%s is assigned to itself", text),
		Suggestion: "delete it, or write to the field (this.name, self.name)",
	}
}

func checkFindings(t *testing.T, hits, want []finding.Finding) {
	t.Helper()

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
	if left.Line != right.Line {
		return left.Line - right.Line
	}
	return compareString(left.Message, right.Message)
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
