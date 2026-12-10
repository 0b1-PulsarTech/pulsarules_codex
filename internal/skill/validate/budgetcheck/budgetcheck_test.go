package budgetcheck

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestOverBudget(t *testing.T) {
	t.Parallel()

	idx := &knowledge.Index{
		Skills: []knowledge.Skill{{ID: "small"}, {ID: "big"}, {ID: "bigger"}, {ID: "broken"}},
	}
	sizes := map[string]int{"small": maxBytes, "big": maxBytes + 1, "bigger": maxBytes + 500}
	render := func(_ *knowledge.Index, skill knowledge.Skill) (string, error) {
		if skill.ID == "broken" {
			return "", errors.New("boom")
		}
		return strings.Repeat("x", sizes[skill.ID]), nil
	}
	want := []string{
		`skill "bigger" renders 16884 bytes, 500 over the 16384-byte budget`,
		`skill "big" renders 16385 bytes, 1 over the 16384-byte budget`,
	}
	if got := overBudget(idx, render); !slices.Equal(got, want) {
		t.Errorf("overBudget = %q, want %q", got, want)
	}
}
