package contract

import (
	"os"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestPosture(t *testing.T) {
	t.Parallel()

	_, embedded, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load embedded knowledge: %v", err)
	}
	source, err := os.ReadFile("../../../knowledge/templates/hooks/posture.txt")
	if err != nil {
		t.Fatalf("read posture source: %v", err)
	}
	got, err := Posture(embedded)
	if err != nil {
		t.Fatalf("Posture: %v", err)
	}
	if got != string(source) {
		t.Errorf("Posture = %q, want the file byte for byte %q", got, source)
	}
	if _, err = Posture(fstest.MapFS{}); err == nil {
		t.Error("Posture with no asset: expected an error, got nil")
	}
}
