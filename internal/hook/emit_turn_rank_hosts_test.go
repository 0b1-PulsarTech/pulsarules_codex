package hook

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
)

func antigravityPayload(session, prompt string) []byte {
	return fmt.Appendf(
		nil,
		`{"conversationId":%q,"lastUserInput":%q,"hookEventName":"PreInvocation","invocationNum":1}`,
		session,
		prompt,
	)
}

func TestSkillRank_Antigravity(t *testing.T) {
	t.Parallel()

	disp, out := newRankDispatcher(t, dialect.Antigravity, rankFacts{})
	session := uniqueSessionID(t)
	payload := antigravityPayload(session, rankPrompt)

	_ = disp.Dispatch("user-prompt", payload)
	first := out.String()
	for _, want := range []string{`"injectSteps"`, "integration-tests", "SKILL.md", ".agents/skills"} {
		if !strings.Contains(first, want) {
			t.Fatalf("first prompt output = %q, want it to contain %q", first, want)
		}
	}
	if strings.Contains(first, "Skill tool") {
		t.Fatalf("output = %q, names the Claude verb", first)
	}

	out.Reset()
	_ = disp.Dispatch("user-prompt", payload)
	if out.Len() != 0 {
		t.Fatalf("repeat prompt wrote %q, want silence", out.String())
	}
}

func TestSkillRank_AntigravityOptOut(t *testing.T) {
	t.Parallel()

	facts := rankFacts{hooks: hookcfg.Entry{SkillRank: hookcfg.SkillRank{Mode: hookcfg.ModeOff}}}
	disp, out := newRankDispatcher(t, dialect.Antigravity, facts)
	_ = disp.Dispatch("user-prompt", antigravityPayload(uniqueSessionID(t), rankPrompt))
	if out.Len() != 0 {
		t.Fatalf("mode off wrote %q, want silence", out.String())
	}
}
