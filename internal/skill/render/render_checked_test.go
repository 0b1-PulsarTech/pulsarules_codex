package render

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderSkill_CheckedByLine(t *testing.T) {
	t.Parallel()

	idx, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	every := func(string) ([]language.ID, bool) { return nil, true }
	rnd, err := NewRenderer(templates, WithAnalyzerLanguages(every))
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	skill, ok := idx.Skill("go-style")
	if !ok {
		t.Fatal("go-style skill missing")
	}
	body, err := rnd.RenderSkill(idx, skill, nil)
	if err != nil {
		t.Fatalf("RenderSkill: %v", err)
	}
	for _, want := range []string{"Checked by: nakedret.", "Checked by: field-shape."} {
		if !strings.Contains(body, want) {
			t.Errorf("go-style body missing %q", want)
		}
	}
}

func TestRenderSkill_CheckedByLanguageCoverage(t *testing.T) {
	t.Parallel()

	idx, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	rnd, err := NewRenderer(templates, WithAnalyzerLanguages(registry.AnalyzerLanguages))
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	testCases := []struct {
		skill, want, unwanted string
	}{
		{skill: "dart-testing", want: "Checked by: missing-test-mirror."},
		{skill: "ts-testing", unwanted: "missing-test-mirror"},
		{skill: "py-testing", unwanted: "missing-test-mirror"},
		{skill: "design-patterns", unwanted: "Checked by: ireturn"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.skill, func(t *testing.T) {
			t.Parallel()

			skill, ok := idx.Skill(testCase.skill)
			if !ok {
				t.Fatalf("%s skill missing", testCase.skill)
			}
			body, renderErr := rnd.RenderSkill(idx, skill, nil)
			if renderErr != nil {
				t.Fatalf("RenderSkill: %v", renderErr)
			}
			if testCase.want != "" && !strings.Contains(body, testCase.want) {
				t.Errorf("%s body missing %q", testCase.skill, testCase.want)
			}
			if testCase.unwanted != "" && strings.Contains(body, testCase.unwanted) {
				t.Errorf("%s body names %q", testCase.skill, testCase.unwanted)
			}
		})
	}
}
