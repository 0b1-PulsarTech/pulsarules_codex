package command

import (
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestDecodeRuffJSON_RecordedSyntaxError(t *testing.T) {
	t.Parallel()

	recorded, err := os.ReadFile("testdata/ruff_syntax_error.json")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	want := []diagnostic{
		{
			code: "invalid-syntax", severity: finding.SeverityError,
			file: "/work/acme/app/broken.py", line: 1,
			message: "Expected a parameter or the end of the parameter list",
		},
		{
			code: "invalid-syntax", severity: finding.SeverityError,
			file: "/work/acme/app/broken.py", line: 1,
			message: "Expected `)`, found newline",
		},
	}
	got, err := decodeRuffJSON(recorded)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("got %+v, %v, want %+v", got, err, want)
	}
}
