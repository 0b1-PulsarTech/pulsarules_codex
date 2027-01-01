package dialect

import "testing"

func TestInput_Opencode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name, payload, want string
	}{
		{
			name: "an edit with a relative path",
			payload: `{"session_id":"s","cwd":"/work","tool_name":"edit","tool_input":` +
				`{"path":"a.go","oldString":"one","newString":"two","replaceAll":true}}`,
			want: `{"session_id":"s","cwd":"/work","tool_name":"Edit","tool_input":` +
				`{"file_path":"/work/a.go","old_string":"one","new_string":"two","replace_all":true}}`,
		},
		{
			name:    "a write with an absolute path",
			payload: `{"cwd":"/work","tool_name":"write","tool_input":{"path":"/else/a.go","content":"x"}}`,
			want: `{"cwd":"/work","tool_name":"Write","tool_input":` +
				`{"file_path":"/else/a.go","content":"x"}}`,
		},
		{
			name:    "a patch",
			payload: `{"tool_name":"patch","tool_input":{"patchText":"*** Begin Patch"}}`,
			want:    `{"tool_name":"apply_patch","tool_input":{"command":"*** Begin Patch"}}`,
		},
		{
			name:    "a compaction",
			payload: `{"session_id":"s","source":"compact"}`,
			want:    `{"session_id":"s","source":"compact"}`,
		},
		{
			name:    "the end of a turn",
			payload: `{"session_id":"s","last_assistant_message":"done"}`,
			want:    `{"session_id":"s","last_assistant_message":"done"}`,
		},
		{name: "a malformed payload", payload: `{`, want: `{}`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := string(Input("opencode", []byte(testCase.payload))); got != testCase.want {
				t.Errorf("Input() = %s, want %s", got, testCase.want)
			}
		})
	}
}
