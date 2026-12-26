package knowledgetest

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Index(tb testing.TB) *knowledge.Index {
	tb.Helper()
	idx, _, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("Load: %v", err)
	}
	return idx
}
