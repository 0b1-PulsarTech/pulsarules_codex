package hook

import (
	"fmt"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
)

func TestSessionStart_ContractStaysShort(t *testing.T) {
	t.Parallel()

	const maxBytes, maxLines = 600, 2
	silent := hookcfg.Entry{Steering: hookcfg.Steering{Level: hookcfg.LevelOff}}
	disp, out, id := trackerFixture{mcp: trackerMCP, hooks: silent}.dispatcher(t)
	_ = disp.Dispatch("session-start", fmt.Appendf(nil, `{"session_id":%q,"source":"startup"}`, id))

	text := extractContext(t, out.String())
	if !strings.Contains(text, "project-router") {
		t.Errorf("the contract does not point to project-router:\n%s", text)
	}
	if len(text) > maxBytes {
		t.Errorf("session text = %d bytes, want at most %d:\n%s", len(text), maxBytes, text)
	}
	lines := strings.Split(strings.ReplaceAll(text, "\n\n", "\n"), "\n")
	if len(lines) > maxLines {
		t.Errorf("session text = %d lines, want at most %d:\n%s", len(lines), maxLines, text)
	}
}

func TestSessionStart_GuidesTheSteeredTools(t *testing.T) {
	t.Parallel()

	disp, out, id := trackerFixture{mcp: trackerMCP}.dispatcher(t)
	_ = disp.Dispatch("session-start", fmt.Appendf(nil, `{"session_id":%q,"source":"startup"}`, id))

	text := extractContext(t, out.String())
	for _, want := range []string{"Code tools wired", "mcp__nav__go_search", "mcp__nav__go_rename_symbol"} {
		if !strings.Contains(text, want) {
			t.Errorf("session text lacks %q:\n%s", want, text)
		}
	}
}

func TestSubagentStart_NamesTheSteeredTools(t *testing.T) {
	t.Parallel()

	const steerLead = "Code tools wired"
	testCases := []struct {
		name    string
		fixture trackerFixture
		want    string
	}{
		{
			"gopls server present",
			trackerFixture{mcp: trackerMCP},
			"mcp__nav__go_search` to find a symbol, `mcp__nav__go_symbol_references`",
		},
		{"no steered server", trackerFixture{mcp: `{"mcpServers":{"tracker":{}}}`}, ""},
		{
			"subagents opted out",
			trackerFixture{mcp: trackerMCP, hooks: hookcfg.Entry{
				PreSearch: hookcfg.PreSearch{Subagents: new(false)},
			}},
			"",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			disp, out, id := testCase.fixture.dispatcher(t)
			_ = disp.Dispatch("subagent-start", fmt.Appendf(nil, `{"session_id":%q}`, id))

			text := extractContext(t, out.String())
			if got := strings.Contains(text, steerLead); got != (testCase.want != "") {
				t.Fatalf("steer line present = %v, want %v:\n%s", got, testCase.want != "", text)
			}
			if testCase.want != "" && !strings.Contains(text, testCase.want) {
				t.Errorf("output lacks %q:\n%s", testCase.want, text)
			}
		})
	}
}

func TestSubagentStart_GivesExploreThePosture(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		agent string
		want  bool
	}{{agent: "Explore", want: true}, {agent: "general-purpose"}}
	for _, testCase := range testCases {
		t.Run(testCase.agent, func(t *testing.T) {
			t.Parallel()

			disp, out, id := trackerFixture{}.dispatcher(t)
			_ = disp.Dispatch("subagent-start",
				fmt.Appendf(nil, `{"session_id":%q,"agent_type":%q}`, id, testCase.agent))

			got := strings.Contains(
				extractContext(t, out.String()),
				"Push to the limits of physics",
			)
			if got != testCase.want {
				t.Errorf("posture present = %t, want %t:\n%s", got, testCase.want, out.String())
			}
		})
	}
}
