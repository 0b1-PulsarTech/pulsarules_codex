package lintformat

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestDecodeDeadnix(t *testing.T) {
	t.Parallel()

	runDecodeCases(t, []moreDecodeCase{{
		"deadnix-json", "deadnix.json",
		[]Diagnostic{
			{
				Code: "dead_code", Severity: finding.SeverityWarning, File: "./dead-binding.nix",
				Line: 1, Message: "Unused let binding: unused",
			},
			{
				Code: "dead_code", Severity: finding.SeverityWarning, File: "./lambda.nix",
				Line: 1, Message: "Unused lambda pattern: pkgs",
			},
			{
				Code: "dead_code", Severity: finding.SeverityWarning, File: "./lambda.nix",
				Line: 1, Message: "Unused lambda pattern: unused",
			},
		},
	}})
}

func TestDecodeStatix(t *testing.T) {
	t.Parallel()

	runDecodeCases(t, []moreDecodeCase{{
		"statix-json", "statix.json",
		[]Diagnostic{
			{
				Code: "1", Severity: finding.SeverityWarning, File: "./cmp.nix", Line: 1,
				Message: "Comparing `x` with boolean literal `true`", Suggestion: "x",
			},
			{
				Code: "2", Severity: finding.SeverityWarning, File: "./empty-let.nix", Line: 1,
				Message: "This let-in expression has no entries", Suggestion: "2",
			},
		},
	}})
}

func TestStatixSeverity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		level string
		want  finding.Severity
	}{
		{"Error", finding.SeverityError},
		{"Warn", finding.SeverityWarning},
		{"Hint", finding.SeverityInfo},
		{"", finding.SeverityInfo},
	}
	for _, testCase := range testCases {
		t.Run(testCase.level, func(t *testing.T) {
			t.Parallel()

			if got := statixSeverity(testCase.level); got != testCase.want {
				t.Fatalf("got %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestDecodeNix_ParseErrors(t *testing.T) {
	t.Parallel()

	deadnix, err := os.ReadFile("../testdata/deadnix_broken.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got, err := DecodeDeadnix(deadnix)
	if err != nil || len(got) != 0 {
		t.Fatalf("deadnix: got %+v, %v, want no diagnostics", got, err)
	}
	statix, err := os.ReadFile("../testdata/statix_broken.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	got, err = DecodeStatix(statix)
	if err != nil || len(got) != 5 {
		t.Fatalf("statix: got %d diagnostics, %v, want 5", len(got), err)
	}
	for _, hit := range got {
		want := Diagnostic{
			Code: "syntax_error", Severity: finding.SeverityError, File: "./broken.nix", Line: 1,
			Message: hit.Message,
		}
		if hit != want || hit.Message == "" {
			t.Fatalf("got %+v, want %+v", hit, want)
		}
	}
}
