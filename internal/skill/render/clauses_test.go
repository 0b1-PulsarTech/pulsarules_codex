package render

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderSkill_ClauseSubset(t *testing.T) {
	t.Parallel()

	idx, rnd := loadRenderer(t)
	skill := knowledge.Skill{
		ID: "subset-probe", Name: "Probe", Description: "d", Languages: []string{"go"},
		ComposeRules:   []string{"errors"},
		ComposeClauses: map[string][]string{"errors": {"match-by-kind", "log-once"}},
	}
	full := skill
	full.ComposeClauses = nil
	whole, err := rnd.RenderSkill(idx, full, nil)
	if err != nil {
		t.Fatalf("render whole: %v", err)
	}
	got, err := rnd.RenderSkill(idx, skill, nil)
	if err != nil {
		t.Fatalf("render subset: %v", err)
	}
	for _, want := range []string{"1. Match an error by kind", "2. Log an error once"} {
		if !strings.Contains(got, want) {
			t.Errorf("subset lacks %q:\n%s", want, got)
		}
	}
	for _, bad := range []string{"Wrap a failure crossing", "#### Examples", "Return `(T, error)`"} {
		if strings.Contains(got, bad) {
			t.Errorf("subset holds %q", bad)
		}
	}
	if len(got) >= len(whole) {
		t.Errorf("subset %d bytes, whole %d bytes: want smaller", len(got), len(whole))
	}
}

func TestRenderSkill_UnknownClause(t *testing.T) {
	t.Parallel()

	idx, rnd := loadRenderer(t)
	skill := knowledge.Skill{
		ID: "subset-probe", Name: "Probe", Description: "d",
		ComposeRules:   []string{"errors"},
		ComposeClauses: map[string][]string{"errors": {"nope"}},
	}
	if _, err := rnd.RenderSkill(idx, skill, nil); err == nil {
		t.Fatal("RenderSkill with an unknown clause succeeded")
	}
}
