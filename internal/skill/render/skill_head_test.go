package render

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderSkill_DropsDescriptionWhenWhenExists(t *testing.T) {
	t.Parallel()

	idx, rnd := loadRenderer(t)
	for _, skill := range idx.Skills {
		if skill.ID == knowledge.RouterSkillID {
			continue
		}
		body, err := rnd.RenderSkill(idx, skill, nil)
		if err != nil {
			t.Fatalf("render %q: %v", skill.ID, err)
		}
		_, afterFrontmatter, _ := strings.Cut(strings.TrimPrefix(body, "---\n"), "\n---\n")
		if strings.Contains(afterFrontmatter, "\n"+skill.Description+"\n") {
			t.Errorf("skill %q has a when section yet repeats its description", skill.ID)
		}
		if strings.Contains(body, "-->\n\n\n") {
			t.Errorf("skill %q renders a double blank line after the install comment", skill.ID)
		}
	}
}

func TestRenderSkill_KeepsDescriptionWithoutWhen(t *testing.T) {
	t.Parallel()

	_, rnd := loadRenderer(t)
	skill := knowledge.Skill{
		ID: "bare", Name: "Bare", Description: "A skill with no composed rule.",
		Triggers: []string{"doing the bare thing"},
	}
	body, err := rnd.RenderSkill(&knowledge.Index{}, skill, nil)
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	want := "# Bare\n\n<!-- Installed by pulsarules_cli; re-run install to update, do not hand-edit. -->\n\n" +
		"A skill with no composed rule.\n\n## Activation conditions\n- doing the bare thing\n"
	if !strings.Contains(body, want) {
		t.Errorf("body lacks the description block:\n%s", body)
	}
	if strings.Contains(body, "-->\n\n\n") {
		t.Errorf("body has a double blank line:\n%s", body)
	}
}

func TestRenderWorkflow_KeepsLinesSharedWithAnotherMember(t *testing.T) {
	t.Parallel()

	idx, rnd := loadRenderer(t)
	workflow, ok := idx.Workflow("feature-development")
	if !ok {
		t.Fatal("feature-development workflow not found")
	}
	body, err := rnd.RenderWorkflow(idx, workflow)
	if err != nil {
		t.Fatalf("RenderWorkflow: %v", err)
	}
	for _, want := range []string{
		"- Side effects in `init()` or at package load.",
		"- [ ] Config-driven impl selection happens only in bootstrap.",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("workflow lost %q", want)
		}
	}
}
