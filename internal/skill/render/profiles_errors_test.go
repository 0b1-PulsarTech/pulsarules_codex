package render

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func renderWithProfiles(t *testing.T, skillID string, profiles ...string) string {
	t.Helper()
	idx, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if err = idx.ApplyProfiles(profiles); err != nil {
		t.Fatalf("ApplyProfiles(%v): %v", profiles, err)
	}
	rnd, err := NewRenderer(templates)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	skill, ok := idx.Skill(skillID)
	if !ok {
		t.Fatalf("missing %s skill", skillID)
	}
	body, err := rnd.RenderSkill(idx, skill, nil)
	if err != nil {
		t.Fatalf("RenderSkill: %v", err)
	}
	return body
}

func TestRenderErrorsResultForm(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		skill     string
		named     string
		isDefault string
	}{
		{"dart-errors", "Errors - Dart named result record", "errors: {result_form: named}"},
		{"ts-errors", "Errors - TypeScript named result object", "errors: {result_form: named}"},
		{"py-errors", "Errors - Python named result", "errors: {result_form: named}"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.skill, func(t *testing.T) {
			t.Parallel()

			base := renderWithProfiles(t, testCase.skill)
			if !strings.Contains(base, testCase.isDefault) {
				t.Errorf("default render lacks %q", testCase.isDefault)
			}
			if strings.Contains(base, testCase.named) {
				t.Errorf("default render contains %q", testCase.named)
			}
			variant := renderWithProfiles(t, testCase.skill, "errors-named")
			if !strings.Contains(variant, testCase.named) {
				t.Errorf("errors-named render lacks %q", testCase.named)
			}
		})
	}
}
