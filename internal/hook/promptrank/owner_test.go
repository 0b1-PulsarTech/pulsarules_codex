package promptrank

import "testing"

func TestOwnerText(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, prompt, want string
	}{
		{"plain", "  fix the parser ", "fix the parser"},
		{"hand-back only", "<agent-message from=\"w\">done</agent-message>", ""},
		{"unclosed hand-back", "<agent-message>done", ""},
		{"owner after block", "<system-reminder>x</system-reminder>\nadd tests", "add tests"},
		{"owner around blocks", "a <cross-session-message>m</cross-session-message> b", "a  b"},
		{"notice", "[SYSTEM NOTIFICATION - NOT USER INPUT] task done", ""},
		{
			"similar tag kept",
			"<agent-messages>x</agent-messages>",
			"<agent-messages>x</agent-messages>",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := OwnerText(testCase.prompt); got != testCase.want {
				t.Fatalf("OwnerText(%q) = %q, want %q", testCase.prompt, got, testCase.want)
			}
		})
	}
}
