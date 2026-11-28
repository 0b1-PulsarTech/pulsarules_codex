package agentcheck

import (
	"maps"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func fixtureRenderer(t *testing.T) *render.Renderer {
	t.Helper()

	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	rnd, err := render.NewRenderer(templates)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	return rnd
}

func bigRule(id string, size int) map[string]string {
	return map[string]string{
		"rules/" + id + ".md": "---\nid: " + id + "\nname: " + id + "\n---\n\n> Big.\n\n" +
			`{{define "must"}}` + "\n" + strings.Repeat("x", size) + "\n{{end}}\n",
	}
}

func skillsYAML(ids ...string) string {
	doc := "skills:\n  - id: project-router\n    name: R\n    description: d\n"
	for _, id := range ids {
		doc += "  - id: " + id + "\n    name: S\n    description: d\n    compose_rules: [" +
			id + "-rule]\n"
	}
	return doc
}

func TestRenderCheck(t *testing.T) {
	t.Parallel()

	hostCount := len(subagent.Hosts())
	oversize := validAgent()
	oversize.body += strings.Repeat("y", 25*1024)
	badTier := validAgent()
	badTier.tier = "huge"
	badRule := validAgent()
	badRule.extra = "compose_rules: [nope]\n"
	preloading := validAgent()
	preloading.extra = "preload_skills: [s1]\n"
	preloadingThree := validAgent()
	preloadingThree.extra = "preload_skills: [s1, s2, s3]\n"
	testCases := []struct {
		name      string
		spec      agentSpec
		files     map[string]string
		wantCount int
		wantText  string
	}{
		{"clean", validAgent(), nil, 0, ""},
		{"rendered file over the cap", oversize, nil, hostCount, "24 KiB"},
		{"unknown tier is left to the enum check", badTier, nil, 0, ""},
		{"unknown composed rule", badRule, nil, 1, `composes unknown rule "nope"`},
		{
			"preload under the cap", preloading,
			merge(bigRule("s1-rule", 7000), map[string]string{"skills.yaml": skillsYAML("s1")}),
			0, "",
		},
		{
			"preload over the cap", preloading,
			merge(bigRule("s1-rule", 9000), map[string]string{"skills.yaml": skillsYAML("s1")}),
			1, "move it to load_skills",
		},
		{
			"preloads over the total", preloadingThree,
			merge(
				bigRule("s1-rule", 7000), bigRule("s2-rule", 7000), bigRule("s3-rule", 7000),
				map[string]string{"skills.yaml": skillsYAML("s1", "s2", "s3")},
			),
			1, "to load_skills",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx := agentIndexWith(t, testCase.files, testCase.spec)
			problems := RenderCheck(fixtureRenderer(t))(idx)
			if len(problems) != testCase.wantCount {
				t.Fatalf(
					"got %d problems, want %d: %v",
					len(problems),
					testCase.wantCount,
					problems,
				)
			}
			for _, problem := range problems {
				if !strings.Contains(problem, testCase.wantText) {
					t.Errorf("problem %q lacks %q", problem, testCase.wantText)
				}
			}
		})
	}
}

func merge(parts ...map[string]string) map[string]string {
	out := map[string]string{}
	for _, part := range parts {
		maps.Copy(out, part)
	}
	return out
}
