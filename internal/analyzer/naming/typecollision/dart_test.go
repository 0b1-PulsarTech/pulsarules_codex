package typecollision

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/dartfixture"
)

func TestAnalyzeDart(t *testing.T) {
	t.Parallel()
	ctx := dartfixture.Context(t, map[string]string{
		"lib/src/users/list.dart":       "class ListResponse {}\nclass Widget {}\n",
		"lib/src/orders/list.dart":      "class ListResponse {}\nclass Widget {}\n",
		"lib/src/invoices/list.dart":    "class ListResponse {}\nclass _HiddenRow {}\n",
		"lib/src/shipping/list.dart":    "class _HiddenRow {}\nclass ShipItem {}\n",
		"lib/src/billing/list.dart":     "class _HiddenRow {}\nclass ShipItem {}\n",
		"test/src/users/list_test.dart": "class ListResponse {}\n",
	})
	hits := NewAnalyzer().Analyze(ctx)
	got := make([]string, 0, len(hits))
	for _, hit := range hits {
		got = append(got, hit.File)
	}
	want := []string{
		"lib/src/invoices/list.dart", "lib/src/orders/list.dart", "lib/src/users/list.dart",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("files = %q, want %q", got, want)
	}
}
