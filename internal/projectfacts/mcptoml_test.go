package projectfacts

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestMCP_CodexTomlServers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		body     string
		wantName string
		wantCmd  string
	}{
		{
			name:     "table form",
			body:     "[mcp_servers.gopls]\ncommand = \"gopls\"\nargs = [\"mcp\"]\n",
			wantName: "gopls",
			wantCmd:  "gopls",
		},
		{
			name:     "renamed server found by command",
			body:     "[mcp_servers.nav]\ncommand = \"/opt/bin/dart\"\n",
			wantName: "nav",
			wantCmd:  "dart",
		},
		{name: "malformed file is empty", body: "[mcp_servers\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "config.toml"), testCase.body)

			servers := New(Inputs{Root: t.TempDir(), CodexDirs: []string{dir}}).MCP()
			if testCase.wantName == "" {
				if servers.Has("gopls") || servers.Has("nav") {
					t.Error("servers found in a malformed file")
				}
				return
			}
			if name, ok := servers.ForCommand(testCase.wantCmd); !ok || name != testCase.wantName {
				t.Errorf(
					"ForCommand(%q) = %q %v, want %q",
					testCase.wantCmd,
					name,
					ok,
					testCase.wantName,
				)
			}
		})
	}
}

func TestMCP_CodexTomlBadServerKeepsTheRest(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "a wrongly typed command on another server",
			body: "[mcp_servers.acme]\ncommand = \"acme\"\n[mcp_servers.other]\ncommand = 3\n",
			want: []string{"acme"},
		},
		{
			name: "a scalar server entry",
			body: "[mcp_servers]\nacme = \"x\"\n[mcp_servers.beta]\ncommand = \"beta\"\n",
			want: []string{"beta"},
		},
		{
			name: "a syntax error elsewhere",
			body: "[mcp_servers.acme]\ncommand = \"acme\"\n[broken\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			writeFile(t, filepath.Join(dir, "config.toml"), testCase.body)

			got := New(Inputs{Root: t.TempDir(), CodexDirs: []string{dir}}).MCP().Names()
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Names() = %v, want %v", got, testCase.want)
			}
		})
	}
}
