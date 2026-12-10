package render

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRenderSkill_HideFromModel(t *testing.T) {
	t.Parallel()

	_, rnd := loadRenderer(t)
	testCases := []struct {
		name   string
		hidden bool
		want   string
	}{
		{
			name: "hidden", hidden: true,
			want: "name: bare\ndescription: A bare skill.\ndisable-model-invocation: true\n---\n",
		},
		{name: "visible", want: "name: bare\ndescription: A bare skill.\n---\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skill := knowledge.Skill{
				ID: "bare", Name: "Bare", Description: "A bare skill.",
				HideFromModel: testCase.hidden,
			}
			body, err := rnd.RenderSkill(&knowledge.Index{}, skill, nil)
			if err != nil {
				t.Fatalf("render: %v", err)
			}
			if !strings.HasPrefix(body, "---\n"+testCase.want) {
				t.Errorf("frontmatter = %q, want prefix %q", body, testCase.want)
			}
		})
	}
}
