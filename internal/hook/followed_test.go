package hook

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"slices"
	"testing"
)

func outcomes(t *testing.T, raw *bytes.Buffer) []string {
	t.Helper()
	var got []string
	for line := range bytes.Lines(raw.Bytes()) {
		var decoded map[string]any
		if err := json.Unmarshal(line, &decoded); err != nil {
			t.Fatalf("decode log line %q: %v", line, err)
		}
		outcome, _ := decoded["outcome"].(string)
		got = append(got, outcome)
	}
	return got
}

func TestFollowed_CountsOnlyTheSteeredServerOncePerDeny(t *testing.T) {
	t.Parallel()

	const lookup = `{"query":"NewServer"}`
	testCases := []struct {
		name      string
		denyFirst bool
		calls     []string
		want      []string
	}{
		{
			name: "an unrelated server after a deny", denyFirst: true,
			calls: []string{"mcp__claude_ai_Claude_Docs__read"}, want: []string{""},
		},
		{
			name: "the steered server after a deny", denyFirst: true,
			calls: []string{"mcp__agent-lsp__find_references"}, want: []string{"followed"},
		},
		{
			name: "a second steered call counts nothing more", denyFirst: true,
			calls: []string{"mcp__agent-lsp__find_references", "mcp__agent-lsp__go_to_symbol"},
			want:  []string{"followed", ""},
		},
		{
			name: "an unrelated call does not spend the deny", denyFirst: true,
			calls: []string{"mcp__claude_ai_Claude_Docs__read", "mcp__agent-lsp__find_references"},
			want:  []string{"", "followed"},
		},
		{
			name:  "the steered server with no deny",
			calls: []string{"mcp__agent-lsp__find_references"}, want: []string{""},
		},
		{
			name: "a built-in tool after a deny", denyFirst: true,
			calls: []string{"Read"}, want: []string{""},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ss := newSteerSession(t, steerFixture{files: goProject()})
			var logs bytes.Buffer
			ss.disp.logger = slog.New(slog.NewJSONHandler(&logs, nil))
			if testCase.denyFirst {
				assertSteer(t, steerCase{want: "deny"}, ss.call("", "Grep", goSearch))
			}
			var got []string
			for _, tool := range testCase.calls {
				logs.Reset()
				_ = ss.disp.Dispatch("tool-calls", steerPayload(ss.session, "", tool, lookup))
				got = append(got, outcomes(t, &logs)...)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("outcomes = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestBumpToolCalls_OnlyRelevantMCPCallsNeedTheDispatcher(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		denyFirst bool
		tool      string
		want      bool
	}{
		{"an unrelated mcp call", false, "mcp__claude_ai_Claude_Docs__read", false},
		{"a built-in tool", false, "Read", false},
		{"a subagent call", false, "Agent", true},
		{"a subagent call under its other name", false, "Task", true},
		{"a capability-checked tool name", false, "mcp__agent-lsp__get_diagnostics", true},
		{"the steered server after a deny", true, "mcp__agent-lsp__find_references", true},
		{"an unrelated mcp call after a deny", true, "mcp__claude_ai_Claude_Docs__read", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ss := newSteerSession(t, steerFixture{files: goProject()})
			if testCase.denyFirst {
				assertSteer(t, steerCase{want: "deny"}, ss.call("", "Grep", goSearch))
			}
			got := BumpToolCalls(steerPayload(ss.session, "", testCase.tool, `{}`))
			if got != testCase.want {
				t.Errorf("BumpToolCalls(%s) = %v, want %v", testCase.tool, got, testCase.want)
			}
		})
	}
}
