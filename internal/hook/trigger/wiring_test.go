package trigger

import (
	"slices"
	"testing"
)

func TestWiringOf(t *testing.T) {
	t.Parallel()

	rows := []Row[fakePayload]{
		{ID: "any", Event: "E0"},
		{ID: "start", Event: "SessionStart", Mode: "session-start"},
		{
			ID: "search", Event: "PreToolUse", Mode: "pre-search",
			Tools: Tools{Claude: "Grep|Glob|Bash", Codex: "Bash"},
		},
		{
			ID: "commit", Event: "PreToolUse", Mode: "pre-search",
			Tools: Tools{Claude: "Bash", Codex: "Bash"},
		},
		{
			ID: "skill", Event: "PostToolUse", Mode: "post-skill",
			Tools: Tools{Claude: "Skill"},
		},
		{
			ID: "tracker", Event: "PostToolUse", Mode: "post-tracker", Tracker: true,
			Tools: Tools{Claude: "mcp__tracker__.*"},
		},
		{ID: "stop", Event: "Stop", Mode: "stop", Timeout: 90},
		{ID: "stop-two", Event: "Stop", Mode: "stop", Timeout: 30},
	}
	want := []Wiring{
		{Event: "SessionStart", Mode: "session-start"},
		{Event: "PreToolUse", Mode: "pre-search", Claude: "Grep|Glob|Bash", Codex: "Bash"},
		{Event: "PostToolUse", Mode: "post-skill", Claude: "Skill", ClaudeOnly: true},
		{
			Event: "PostToolUse", Mode: "post-tracker", Claude: "mcp__tracker__.*",
			ClaudeOnly: true, Tracker: true,
		},
		{Event: "Stop", Mode: "stop", Timeout: 90},
	}

	got := WiringOf(rows)

	if !slices.Equal(got, want) {
		t.Errorf("WiringOf =\n%+v\nwant\n%+v", got, want)
	}
}

func TestWiringOf_ClaudeOnlyNeedsNoCodexMatcher(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rows []Row[fakePayload]
		want bool
	}{
		{
			name: "a mode with one Claude-only row and one shared row reaches Codex",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "E", Mode: "m", Tools: Tools{Claude: "Skill"}},
				{ID: "b", Event: "E", Mode: "m", Tools: Tools{Claude: "Bash", Codex: "Bash"}},
			},
			want: false,
		},
		{
			name: "the shared row first gives the same answer",
			rows: []Row[fakePayload]{
				{ID: "b", Event: "E", Mode: "m", Tools: Tools{Claude: "Bash", Codex: "Bash"}},
				{ID: "a", Event: "E", Mode: "m", Tools: Tools{Claude: "Skill"}},
			},
			want: false,
		},
		{
			name: "a flagged row after a shared row does not decide",
			rows: []Row[fakePayload]{
				{ID: "b", Event: "E", Mode: "m", Tools: Tools{Claude: "Bash", Codex: "Bash"}},
				{ID: "a", Event: "E", Mode: "m", ClaudeOnly: true},
			},
			want: false,
		},
		{
			name: "a flagged row before a shared row does not decide",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "E", Mode: "m", ClaudeOnly: true},
				{ID: "b", Event: "E", Mode: "m", Tools: Tools{Claude: "Bash", Codex: "Bash"}},
			},
			want: false,
		},
		{
			name: "flagged rows alone keep the mode out of Codex",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "E", Mode: "m", ClaudeOnly: true},
				{ID: "b", Event: "E", Mode: "m", ClaudeOnly: true},
			},
			want: true,
		},
		{
			name: "only Claude-only rows keep the mode out of Codex",
			rows: []Row[fakePayload]{
				{ID: "a", Event: "E", Mode: "m", Tools: Tools{Claude: "Skill"}},
				{ID: "b", Event: "E", Mode: "m", Tools: Tools{Claude: "Bash"}},
			},
			want: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := WiringOf(testCase.rows)

			if len(got) != 1 || got[0].ClaudeOnly != testCase.want {
				t.Errorf("WiringOf = %+v, want one mode with ClaudeOnly %v", got, testCase.want)
			}
		})
	}
}
