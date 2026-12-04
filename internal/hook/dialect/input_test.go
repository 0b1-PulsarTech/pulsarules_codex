package dialect

import (
	"encoding/json"
	"testing"
)

func TestInput_Antigravity(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		payload string
		want    string
	}{
		{
			"write file",
			`{"conversationId":"c1","cwd":"/work/acme","hookEventName":"PreToolUse",` +
				`"toolCall":{"id":"t1","name":"write_file",` +
				`"args":{"Path":"/work/acme/a.go","Content":"package a"}}}`,
			`{"session_id":"c1","cwd":"/work/acme","tool_name":"Write",` +
				`"tool_input":{"file_path":"/work/acme/a.go","content":"package a"}}`,
		},
		{
			"edit file with the first workspace as cwd",
			`{"conversationId":"c2","workspacePaths":["/work/acme","/work/other"],` +
				`"toolCall":{"name":"edit_file","args":{"Path":"/work/acme/a.go",` +
				`"Target":"old","Replacement":"new"}}}`,
			`{"session_id":"c2","cwd":"/work/acme","tool_name":"Edit",` +
				`"tool_input":{"file_path":"/work/acme/a.go","old_string":"old","new_string":"new"}}`,
		},
		{
			"stop loop guard",
			`{"conversationId":"c3","hookEventName":"Stop","continuationActive":true}`,
			`{"session_id":"c3","stop_hook_active":true}`,
		},
		{
			"prompt and unknown tool",
			`{"conversationId":"c4","lastUserInput":"hi","toolCall":{"name":"run_command","args":{}}}`,
			`{"session_id":"c4","tool_name":"run_command","prompt":"hi"}`,
		},
		{
			"pre-invocation is per call",
			`{"conversationId":"c5","lastUserInput":"hi","hookEventName":"PreInvocation"}`,
			`{"session_id":"c5","prompt":"hi","per_call":true}`,
		},
		{"malformed degrades to empty", `not json`, `{}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Input(Antigravity, []byte(testCase.payload))
			var gotDoc, wantDoc map[string]any
			if err := json.Unmarshal(got, &gotDoc); err != nil {
				t.Fatalf("Input() = %q is not JSON: %v", got, err)
			}
			if err := json.Unmarshal([]byte(testCase.want), &wantDoc); err != nil {
				t.Fatalf("bad want: %v", err)
			}
			gotText, wantText := mustMarshal(t, gotDoc), mustMarshal(t, wantDoc)
			if gotText != wantText {
				t.Errorf("Input() = %s, want %s", gotText, wantText)
			}
		})
	}
}

func TestInput_OtherDialectsPassThrough(t *testing.T) {
	t.Parallel()

	const raw = `{"session_id":"x","tool_name":"Edit"}`
	for _, name := range []string{"", Claude, Codex} {
		if got := string(Input(name, []byte(raw))); got != raw {
			t.Errorf("Input(%q) = %q, want it untouched", name, got)
		}
	}
}

func mustMarshal(t *testing.T, doc map[string]any) string {
	t.Helper()
	encoded, err := json.Marshal(doc)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return string(encoded)
}
