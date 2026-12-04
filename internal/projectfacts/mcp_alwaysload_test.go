package projectfacts

import (
	"path/filepath"
	"testing"
)

func TestMCP_AlwaysLoadComesFromTheEntry(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want bool
	}{
		{
			"entry pinned always loaded",
			`{"mcpServers":{"nav":{"command":"gopls","alwaysLoad":true}}}`,
			true,
		},
		{"entry left to deferral", `{"mcpServers":{"nav":{"command":"gopls"}}}`, false},
		{"entry opted out", `{"mcpServers":{"nav":{"command":"gopls","alwaysLoad":false}}}`, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			file := filepath.Join(t.TempDir(), "claude.json")
			writeFile(t, file, testCase.body)

			servers := New(Inputs{Root: root, MCPFiles: []string{file}}).MCP()
			srv, found := servers.Get("nav")
			if !found {
				t.Fatal("server nav not found")
			}
			if srv.AlwaysLoad != testCase.want {
				t.Errorf("AlwaysLoad = %v, want %v", srv.AlwaysLoad, testCase.want)
			}
		})
	}
}
