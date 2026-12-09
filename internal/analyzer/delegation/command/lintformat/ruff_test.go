package lintformat

import (
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestDecodeRuffJSON_RecordedSyntaxError(t *testing.T) {
	t.Parallel()

	recorded, err := os.ReadFile("../testdata/ruff_syntax_error.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	want := []Diagnostic{
		{
			Code: "invalid-syntax", Severity: finding.SeverityError,
			File: "/work/acme/app/broken.py", Line: 1,
			Message: "Expected a parameter or the end of the parameter list",
		},
		{
			Code: "invalid-syntax", Severity: finding.SeverityError,
			File: "/work/acme/app/broken.py", Line: 1,
			Message: "Expected `)`, found newline",
		},
	}
	got, err := DecodeRuff(recorded)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}
