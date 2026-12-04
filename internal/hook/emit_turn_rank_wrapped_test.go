package hook

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
)

func TestSkillRank_HarnessWrappedPrompts(t *testing.T) {
	t.Parallel()

	handBack := "<agent-message from=\"worker\">" + rankPrompt + "</agent-message>"
	reminder := "<system-reminder>context</system-reminder>\n"
	testCases := []struct {
		name     string
		prompt   string
		wantRank bool
	}{
		{"hand-back", handBack, false},
		{"hand-back after whitespace", "\n  " + handBack, false},
		{"hand-back after reminder", reminder + handBack, false},
		{
			"task notification tag",
			"<task-notification>" + rankPrompt + "</task-notification>",
			false,
		},
		{"system notification", "[SYSTEM NOTIFICATION - NOT USER INPUT]\n" + rankPrompt, false},
		{
			"cross session",
			"<cross-session-message from=\"peer\">" + rankPrompt + "</cross-session-message>",
			false,
		},
		{"owner text after hand-back", handBack + "\n" + rankPrompt, true},
		{"plain owner prompt", rankPrompt, true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			disp, out := newRankDispatcher(t, dialect.Claude, rankFacts{})
			_ = disp.Dispatch("user-prompt", rankPayload(uniqueSessionID(t), testCase.prompt, ""))
			got := strings.Contains(out.String(), "integration-tests")
			if got != testCase.wantRank {
				t.Fatalf("ranked = %v, want %v; output %q", got, testCase.wantRank, out.String())
			}
		})
	}
}
