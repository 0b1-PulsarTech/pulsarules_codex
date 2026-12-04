package subagent

import (
	"strings"
	"testing"
)

func TestRenderCursor_Fields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		index        int
		wantReadonly any
		wantContract bool
	}{
		{"read-only is restricted", 0, true, true},
		{"writer is not", 1, nil, false},
		{"plan-file may write its plan", 2, nil, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[testCase.index].agent
			file, err := renderCursor(agent, "body")
			if err != nil {
				t.Fatalf("renderCursor: %v", err)
			}
			if file.Name != agent.ID+".md" {
				t.Errorf("name = %q", file.Name)
			}
			front := frontmatterOf(t, string(file.Body))
			if front["name"] != agent.ID || front["description"] != agent.Description {
				t.Errorf("front = %v", front)
			}
			if front["readonly"] != testCase.wantReadonly {
				t.Errorf("readonly = %v, want %v", front["readonly"], testCase.wantReadonly)
			}
			if _, has := front["model"]; has {
				t.Error("cursor lets the user pick the provider; model key must be absent")
			}
			has := strings.Contains(string(file.Body), residualContract(agent.Access)) &&
				residualContract(agent.Access) != ""
			if has != testCase.wantContract {
				t.Errorf("contract present = %v, want %v", has, testCase.wantContract)
			}
		})
	}
}
