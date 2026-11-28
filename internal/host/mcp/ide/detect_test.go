package ide

import (
	"encoding/json"
	"testing"
)

func TestReason(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		key   string
		entry string
		want  string
	}{
		{name: "known name goland", key: "goland", entry: `{"command":"x"}`, want: ReasonName},
		{name: "known name mixed case", key: "JetBrains", entry: `{}`, want: ReasonName},
		{name: "known name as a token", key: "intellij-idea", entry: `{}`, want: ReasonName},
		{name: "underscore token", key: "my_vscode", entry: `{}`, want: ReasonName},
		{
			name: "bare idea is too generic", key: "idea-notes",
			entry: `{"url":"https://svc.example.test/mcp"}`,
		},
		{name: "bare cursor is too generic", key: "cursor", entry: `{"command":"pg-mcp"}`},
		{name: "cursor-db", key: "cursor-db", entry: `{"command":"pg-mcp"}`},
		{name: "unrelated name", key: "gopls", entry: `{"command":"gopls"}`},
		{name: "substring is not a token", key: "goland2x", entry: `{}`},
		{
			name: "localhost ide port", key: "x",
			entry: `{"type":"http","url":"http://127.0.0` + `.1:64342/stream"}`, want: ReasonPort,
		},
		{
			name:  "localhost built-in port",
			key:   "x",
			entry: `{"type":"http","url":"http://localhost:63342/mcp"}`,
			want:  ReasonPort,
		},
		{
			name:  "upper case localhost",
			key:   "x",
			entry: `{"type":"sse","url":"http://LOCALHOST:64342/sse"}`,
			want:  ReasonPort,
		},
		{
			name:  "ipv6 loopback ide port",
			key:   "x",
			entry: `{"type":"http","url":"http://[::1]:64342/mcp"}`,
			want:  ReasonPort,
		},
		{
			name:  "localhost other port over http",
			key:   "x",
			entry: `{"type":"http","url":"http://localhost:3000/mcp"}`,
		},
		{
			name:  "remote host on an ide port",
			key:   "x",
			entry: `{"type":"http","url":"https://svc.example.test:64342/mcp"}`,
		},
		{
			name:  "sse to localhost on another port",
			key:   "x",
			entry: `{"type":"sse","url":"http://localhost:8000/sse"}`,
		},
		{name: "unparseable url", key: "x", entry: `{"type":"sse","url":"http://[bad"}`},
		{name: "entry is not an object", key: "x", entry: `"text"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := Reason(testCase.key, json.RawMessage(testCase.entry)); got != testCase.want {
				t.Errorf(
					"Reason(%q, %s) = %q, want %q",
					testCase.key, testCase.entry, got, testCase.want,
				)
			}
		})
	}
}
