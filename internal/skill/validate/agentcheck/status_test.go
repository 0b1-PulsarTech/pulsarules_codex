package agentcheck

import "testing"

func TestSubagents_ReturnStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		body        string
		wantProblem string
	}{
		{
			"names all three statuses",
			"## Return contract\n\nStatus PASS, ISSUES or BLOCKED, then the notes.\n",
			"",
		},
		{
			"no status",
			"## Return contract\n\nReturn the notes.\n",
			"PASS, ISSUES and BLOCKED",
		},
		{
			"one status missing",
			"## Return contract\n\nStatus PASS or ISSUES.\n",
			"PASS, ISSUES and BLOCKED",
		},
		{
			"status only in an earlier section",
			"PASS ISSUES BLOCKED\n\n## Return contract\n\nReturn the notes.\n",
			"PASS, ISSUES and BLOCKED",
		},
		{
			"status in the section before the next heading",
			"## Return contract\n\nPASS, ISSUES or BLOCKED.\n\n## Other\n\nText.\n",
			"",
		},
		{
			"status only in a later section",
			"## Return contract\n\nReturn the notes.\n\n## Other\n\nPASS ISSUES BLOCKED\n",
			"PASS, ISSUES and BLOCKED",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			spec := validAgent()
			spec.body = testCase.body
			assertSingleProblem(t, Subagents, agentIndex(t, spec), testCase.wantProblem)
		})
	}
}
