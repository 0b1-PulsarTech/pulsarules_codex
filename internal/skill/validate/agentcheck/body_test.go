package agentcheck

import (
	"testing"
)

func TestSubagents_Compositions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		mutate      func(*agentSpec)
		wantProblem string
	}{
		{
			"unknown rule",
			func(spec *agentSpec) { spec.extra = "compose_rules: [ghost]\n" },
			`unknown rule "ghost"`,
		},
		{
			"unknown pattern",
			func(spec *agentSpec) { spec.extra = "compose_patterns: [ghost]\n" },
			`unknown pattern "ghost"`,
		},
		{
			"known compositions",
			func(spec *agentSpec) { spec.extra = "compose_rules: [naming]\ncompose_patterns: [pat]\n" },
			"",
		},
		{
			"unknown section",
			func(spec *agentSpec) { spec.extra = "sections: [bogus]\n" },
			`section "bogus"`,
		},
		{"known section", func(spec *agentSpec) { spec.extra = "sections: [must]\n" }, ""},
		{
			"last canonical section",
			func(spec *agentSpec) { spec.extra = "sections: [outputs]\n" },
			"",
		},
		{
			"review findings on a writer",
			func(spec *agentSpec) { spec.access, spec.extra = "writer", "compose_rules: [review-findings]\n" },
			"must be read-only",
		},
		{
			"unknown language",
			func(spec *agentSpec) { spec.extra = "languages: [klingon]\n" },
			`language "klingon"`,
		},
		{"known language", func(spec *agentSpec) { spec.extra = "languages: [go]\n" }, ""},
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

func TestSubagents_Body(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		mutate      func(*agentSpec)
		wantProblem string
	}{
		{"empty body", func(spec *agentSpec) { spec.body = "\n" }, "has an empty body"},
		{
			"no return contract",
			func(spec *agentSpec) { spec.body = "Just do it.\n" },
			"## Return contract",
		},
		{
			"names a host",
			func(spec *agentSpec) { spec.body += "Works in Claude Code.\n" },
			"names a host",
		},
		{
			"names a host tool",
			func(spec *agentSpec) { spec.body += "Use `NotebookEdit` often.\n" },
			"host tool",
		},
		{
			"read-only commits",
			func(spec *agentSpec) { spec.body += "Then git commit the notes.\n" },
			"git commit",
		},
		{
			"plan-file pushes",
			func(spec *agentSpec) { spec.access, spec.body = "plan-file", spec.body+"Run git push now.\n" },
			"git push",
		},
		{
			"writer may commit",
			func(spec *agentSpec) { spec.access, spec.body = "writer", spec.body+"Run git commit now.\n" },
			"",
		},
		{
			"read-only forbids commit",
			func(spec *agentSpec) { spec.body += "Never git commit.\n" },
			"",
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

func TestSubagents_ContractRule(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		extra       string
		wantProblem string
	}{
		{"composes the contract", "compose_rules: [subagent-contract]\n", ""},
		{"missing the contract", "compose_rules: [naming]\n", "does not compose"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := validAgent()
			spec.extra, spec.noContract = testCase.extra, true
			assertSingleProblem(t, Subagents, agentIndex(t, spec), testCase.wantProblem)
		})
	}
}
