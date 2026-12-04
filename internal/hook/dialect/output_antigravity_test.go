package dialect

import "testing"

func TestOutput_TakeAntigravity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		event   string
		context string
		denial  string
		want    string
	}{
		{"nothing", "PreToolUse", "", "", ""},
		{
			"session start injects a system message", "SessionStart", "contract", "",
			`{"injectSteps":[{"systemMessage":{"systemMessage":"contract"}}]}` + "\n",
		},
		{
			"user prompt injects a system message", "UserPromptSubmit", "load the skill", "",
			`{"injectSteps":[{"systemMessage":{"systemMessage":"load the skill"}}]}` + "\n",
		},
		{
			"pre tool use context rides an allow", "PreToolUse", "check the router", "",
			`{"decision":"allow","reason":"check the router"}` + "\n",
		},
		{
			"pre tool use denial blocks", "PreToolUse", "", "use the MCP",
			`{"decision":"deny","reason":"use the MCP"}` + "\n",
		},
		{
			"stop keeps the agent running", "Stop", "fix the findings", "",
			`{"decision":"continue","reason":"fix the findings"}` + "\n",
		},
		{"post tool use has no channel for text", "PostToolUse", "finding", "", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			out := NewOutput(Antigravity)
			if testCase.context != "" {
				out.Add(testCase.event, testCase.context)
			}
			if testCase.denial != "" {
				out.Deny(testCase.event, testCase.denial)
			}
			got, err := out.Take()
			if err != nil {
				t.Fatalf("Take() error = %v", err)
			}
			if string(got) != testCase.want {
				t.Errorf("Take() = %q, want %q", got, testCase.want)
			}
		})
	}
}
