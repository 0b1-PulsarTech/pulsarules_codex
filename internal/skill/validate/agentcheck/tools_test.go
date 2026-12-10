package agentcheck

import "testing"

func TestSubagents_MCPDeclaration(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		mutate      func(*agentSpec)
		wantProblem string
	}{
		{"explicit empty declaration", func(*agentSpec) {}, ""},
		{"named servers", func(spec *agentSpec) { spec.mcp = "[gopls]" }, ""},
		{"no declaration", func(spec *agentSpec) { spec.mcp = "" }, "declares no mcp"},
		{
			"wildcard on a read-only agent",
			func(spec *agentSpec) { spec.mcp = `["*"]` },
			"read-only",
		},
		{
			"wildcard on a plan-file agent",
			func(spec *agentSpec) { spec.access, spec.mcp = "plan-file", `["*"]` },
			"plan-file",
		},
		{
			"wildcard on a tests-only agent",
			func(spec *agentSpec) { spec.access, spec.mcp = "tests-only", `["*"]` },
			"tests-only",
		},
		{
			"wildcard on a writer",
			func(spec *agentSpec) { spec.access, spec.mcp = "writer", `["*"]` },
			"",
		},
		{
			"blank server name",
			func(spec *agentSpec) { spec.mcp = `[""]` },
			"blank mcp server",
		},
		{
			"unknown server",
			func(spec *agentSpec) { spec.mcp = "[acme]" },
			"unknown mcp server",
		},
		{
			"duplicate server",
			func(spec *agentSpec) { spec.mcp = "[gopls, gopls]" },
			"lists mcp server",
		},
		{
			"qualified tool name",
			func(spec *agentSpec) { spec.mcp = "[mcp__gopls]" },
			"server name",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := validAgent()
			testCase.mutate(&spec)
			assertSingleProblem(t, Subagents, agentIndex(t, spec), testCase.wantProblem)
		})
	}
}
