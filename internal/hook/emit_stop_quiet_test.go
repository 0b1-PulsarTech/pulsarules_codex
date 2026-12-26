package hook

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func quietLine(t *testing.T, role string, blocks ...map[string]any) string {
	t.Helper()
	line, err := json.Marshal(map[string]any{
		"type": role, "message": map[string]any{"role": role, "content": blocks},
	})
	if err != nil {
		t.Fatal(err)
	}
	return string(line) + "\n"
}

func textBlock(text string) map[string]any {
	return map[string]any{"type": "text", "text": text}
}

func toolBlock(name string) map[string]any {
	return map[string]any{"type": "tool_use", "name": name, "input": map[string]any{}}
}

func TestDispatchStop_StaysQuietWhenTheUserIsWaitedOnOrPaused(t *testing.T) {
	t.Parallel()

	user := func(text string) string { return quietLine(t, "user", textBlock(text)) }
	reply := func(text string) string { return quietLine(t, "assistant", textBlock(text)) }
	testCases := []struct {
		name      string
		lines     string
		lastReply string
		wantQuiet bool
	}{
		{"normal turn", user("fix the bug") + reply("Fixed."), "", false},
		{"ends in a question", user("fix it") + reply("Which file do you mean?  \n"), "", true},
		{"question wrapped in markdown", user("go") + reply("Shall I use **option A?**"), "", true},
		{
			"question mark mid text only",
			user("go") + reply("Why? Because it broke. Done."),
			"",
			false,
		},
		{
			"ask user question tool",
			user(
				"go",
			) + quietLine(
				t,
				"assistant",
				textBlock("Options."),
				toolBlock("AskUserQuestion"),
			),
			"",
			true,
		},
		{
			"ask tool from an earlier turn",
			quietLine(t, "assistant", toolBlock("AskUserQuestion")) + user("yes") + reply("Done."),
			"", false,
		},
		{"user paused in english", reply("Working.") + user("wait, hold on"), "Working.", true},
		{"user paused in portuguese", reply("Working.") + user("Pare por favor"), "Working.", true},
		{
			"hook text after the pause is ignored",
			user("stop") + user("<system-reminder>go on</system-reminder>"), "Working.", true,
		},
		{
			"stop word inside a long request",
			user("please stop using sed and write the parser for the new config format"),
			"Done.", false,
		},
		{"field wins without a transcript", "", "Ready to merge?", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			vcstest.Init(t, dir)
			seedFiles(t, dir, 1)
			path := filepath.Join(t.TempDir(), "session.jsonl")
			if err := os.WriteFile(path, []byte(testCase.lines), 0o600); err != nil {
				t.Fatal(err)
			}
			disp, out := dispatchCapture(Deps{
				ProjectDir: dir, Governance: stubGovernance("\nblock\n", 1),
			})
			payload := fmt.Appendf(nil,
				`{"session_id":%q,"transcript_path":%q,"last_assistant_message":%q}`,
				uniqueSessionID(t), path, testCase.lastReply)

			_ = disp.Dispatch("stop", payload)

			quiet := strings.TrimSpace(out.String()) == ""
			if quiet != testCase.wantQuiet {
				t.Fatalf("quiet = %v, want %v; output %q", quiet, testCase.wantQuiet, out.String())
			}
		})
	}
}
