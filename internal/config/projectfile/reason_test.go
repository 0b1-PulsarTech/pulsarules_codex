package projectfile

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
)

func TestApplyTo_overrideReason(t *testing.T) {
	t.Parallel()

	content := "version: 1\noverrides:\n  - files: [gen/**]\n    analyzers:\n" +
		"      single-letter-name: {enabled: false, reason: generated code}\n"
	file, err := decodeFile([]byte(content))
	if err != nil {
		t.Fatalf("decodeFile() error = %v", err)
	}
	cfg := config.Defaults()
	if err = file.ApplyTo(cfg); err != nil {
		t.Fatalf("ApplyTo() error = %v", err)
	}
	got := cfg.Overrides[0].Analyzers["single-letter-name"].Reason
	if got != "generated code" {
		t.Errorf("Reason = %q, want %q", got, "generated code")
	}
}
