package subagent

import (
	"slices"
	"strings"
	"testing"
)

func TestRenderOpencode_Permissions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		index int
		want  []string
	}{
		{"read-only with web denied", 0, []string{"subagent", "edit", "webfetch", "websearch"}},
		{"writer", 1, []string{"subagent"}},
		{"plan-file", 2, []string{"subagent", "edit", "shell", "webfetch", "websearch"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file, err := renderOpencode(fixtureAgents()[testCase.index].agent, "body")
			if err != nil {
				t.Fatalf("renderOpencode: %v", err)
			}
			front := frontmatterOf(t, string(file.Body))
			if front["mode"] != "subagent" {
				t.Errorf("mode = %v, want subagent", front["mode"])
			}
			rules, _ := front["permissions"].([]any)
			var actions []string
			for _, rule := range rules {
				entry, _ := rule.(map[string]any)
				if entry["effect"] != "deny" || entry["resource"] != "*" {
					t.Errorf("rule = %v, want a deny on *", entry)
				}
				action, _ := entry["action"].(string)
				actions = append(actions, action)
			}
			if !slices.Equal(actions, testCase.want) {
				t.Errorf("actions = %v, want %v", actions, testCase.want)
			}
		})
	}
}

func TestRenderOpencode_PlanFileContractAndNoModel(t *testing.T) {
	t.Parallel()

	file, err := renderOpencode(fixtureAgents()[2].agent, "body")
	if err != nil {
		t.Fatalf("renderOpencode: %v", err)
	}
	doc := string(file.Body)
	if !strings.Contains(doc, "return the plan as your final message") {
		t.Errorf("plan-file contract missing:\n%s", doc)
	}
	if _, has := frontmatterOf(t, doc)["model"]; has {
		t.Error("opencode inherits the session model; model key must be absent")
	}
}
