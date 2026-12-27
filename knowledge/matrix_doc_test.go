package knowledge

import (
	"os"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family/matrix"
)

func TestMatrixDoc_MatchesFamilies(t *testing.T) {
	t.Parallel()

	const docPath = "../docs/reference/go-dart-matrix.md"
	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	table := matrix.Render(idx.Families)
	raw, err := os.ReadFile(docPath)
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("UPDATE_GOLDEN") != "" {
		updated, spliceErr := matrix.Splice(string(raw), table)
		if spliceErr != nil {
			t.Fatalf("splice: %v", spliceErr)
		}
		if err = os.WriteFile(docPath, []byte(updated), 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	got, err := matrix.Region(string(raw))
	if err != nil {
		t.Fatalf("region: %v", err)
	}
	if got != table {
		t.Errorf(
			"%s differs from the families; rerun with UPDATE_GOLDEN=1 and review the diff",
			docPath,
		)
	}
}
