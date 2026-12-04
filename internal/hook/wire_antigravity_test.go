package hook

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/dialect"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestDispatch_AntigravityShapes(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	skills := t.TempDir()
	installSkillFixture(t, skills, "go-style")
	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	session := uniqueSessionID(t)
	disp, out := dispatchCapture(
		Deps{Index: idx, ProjectDir: dir, SkillsDir: skills, Dialect: dialect.Antigravity},
	)

	_ = disp.Dispatch("session-start", []byte(
		`{"conversationId":"`+session+`","hookEventName":"SessionStart","cwd":"`+dir+`"}`,
	))
	if got := out.String(); !strings.HasPrefix(got, `{"injectSteps":[{"systemMessage":`) {
		t.Errorf("session-start output = %q", got)
	}

	out.Reset()
	_ = disp.Dispatch("pre-edit", []byte(
		`{"conversationId":"`+session+`","hookEventName":"PreToolUse","cwd":"`+dir+`",`+
			`"toolCall":{"name":"write_file","args":{"Path":"`+dir+`/a.go","Content":"package a"}}}`,
	))
	if got := out.String(); !strings.HasPrefix(got, `{"decision":"allow","reason":`) {
		t.Errorf("pre-edit output = %q", got)
	}
}
