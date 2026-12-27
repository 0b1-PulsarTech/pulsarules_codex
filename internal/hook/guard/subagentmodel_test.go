package guard

import "testing"

func TestLeavesModelOpen(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		made call
		want bool
	}{
		{"no type and no model", call{Tool: "Agent"}, true},
		{"a type with no model of its own", call{Tool: "Agent", SubagentType: "acme-open"}, true},
		{"the older tool name", call{Tool: "Task", SubagentType: "acme-open"}, true},
		{"a model in the call", call{Tool: "Agent", Model: "haiku"}, false},
		{"a type that pins its model", call{Tool: "Agent", SubagentType: "acme-pinned"}, false},
		{"a fork", call{Tool: "Agent", SubagentType: "fork"}, false},
		{"another tool", call{Tool: "Bash"}, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := testCase.made.leavesModelOpen(func(agentType string) bool {
				return agentType == "acme-pinned"
			})
			if got != testCase.want {
				t.Errorf("leavesModelOpen() = %v, want %v", got, testCase.want)
			}
		})
	}
}
