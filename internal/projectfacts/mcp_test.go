package projectfacts

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestMCP_JSONSources(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		body     func(root string) string
		wantName string
	}{
		{
			name:     "top level server",
			body:     func(string) string { return `{"mcpServers":{"alpha":{"command":"alpha"}}}` },
			wantName: "alpha",
		},
		{
			name: "local scope by project dir",
			body: func(root string) string {
				return `{"projects":{"` + root + `":{"mcpServers":{"beta":{"command":"beta"}}}}}`
			},
			wantName: "beta",
		},
		{
			name:     "malformed file is not configured",
			body:     func(string) string { return `{"mcpServers":` },
			wantName: "",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			file := filepath.Join(t.TempDir(), "claude.json")
			writeFile(t, file, testCase.body(root))

			servers := New(Inputs{Root: root, MCPFiles: []string{file}}).MCP()
			if testCase.wantName == "" {
				if servers.Has("alpha") || servers.Has("beta") {
					t.Error("servers found in a malformed file")
				}
				return
			}
			if !servers.Has(testCase.wantName) {
				t.Errorf("Has(%q) = false", testCase.wantName)
			}
		})
	}
}

func TestMCP_SymlinkedProjectDirMatchesRealKey(t *testing.T) {
	t.Parallel()

	target, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatalf("EvalSymlinks: %v", err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err = os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	file := filepath.Join(t.TempDir(), "claude.json")
	writeFile(t, file, `{"projects":{"`+target+`":{"mcpServers":{"gamma":{"command":"gamma"}}}}}`)

	if !New(Inputs{Root: link, MCPFiles: []string{file}}).MCP().Has("gamma") {
		t.Error("a symlinked project dir missed projects[realpath]")
	}
}

func TestMCP_ForCommandFindsRenamedServer(t *testing.T) {
	t.Parallel()

	file := filepath.Join(t.TempDir(), ".mcp.json")
	writeFile(
		t,
		file,
		`{"mcpServers":{"my-go":{"command":"/usr/bin/gopls","args":["mcp"]},"other":{"type":"http"}}}`,
	)

	servers := New(Inputs{Root: t.TempDir(), MCPFiles: []string{file}}).MCP()
	if name, ok := servers.ForCommand("gopls"); !ok || name != "my-go" {
		t.Errorf("ForCommand(gopls) = %q %v, want my-go", name, ok)
	}
	if _, ok := servers.ForCommand("dart"); ok {
		t.Error("ForCommand(dart) found a server")
	}
	if !servers.Has("other") {
		t.Error("a server without a command was dropped")
	}
}

func TestMCP_BadEntryKeepsTheFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want []string
	}{
		{
			name: "a wrongly typed project entry",
			body: `{"mcpServers":{"acme":{}},"projects":{"/other":[]}}`,
			want: []string{"acme"},
		},
		{
			name: "a wrongly typed servers key",
			body: `{"mcpServers":[],"projects":{"ROOT":{"mcpServers":{"beta":{}}}}}`,
			want: []string{"beta"},
		},
		{
			name: "a wrongly typed server body",
			body: `{"mcpServers":{"acme":{"command":3},"gamma":{"command":"gamma"}}}`,
			want: []string{"acme", "gamma"},
		},
		{name: "a top level array", body: `[]`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			file := filepath.Join(t.TempDir(), "claude.json")
			writeFile(t, file, strings.ReplaceAll(testCase.body, "ROOT", root))

			got := New(Inputs{Root: root, MCPFiles: []string{file}}).MCP().Names()
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Names() = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestMCP_LocalScopeWinsOverTopLevel(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	file := filepath.Join(t.TempDir(), "claude.json")
	writeFile(t, file, `{"mcpServers":{"nav":{"command":"top"}},`+
		`"projects":{"`+root+`":{"mcpServers":{"nav":{"command":"local"}}}}}`)

	srv, ok := New(Inputs{Root: root, MCPFiles: []string{file}}).MCP().Get("nav")
	if !ok || srv.Command != "local" {
		t.Errorf("Get(nav) = %+v %v, want command local", srv, ok)
	}
}

func TestMCP_ForSeesOnlyOneHost(t *testing.T) {
	t.Parallel()

	jsonFile := filepath.Join(t.TempDir(), ".mcp.json")
	writeFile(t, jsonFile, `{"mcpServers":{"nav":{"command":"gopls"}}}`)
	codexDir := t.TempDir()
	writeFile(t, filepath.Join(codexDir, "config.toml"),
		"[mcp_servers.nav]\ncommand = \"gopls\"\n[mcp_servers.dart]\ncommand = \"dart\"\n")
	servers := New(Inputs{
		Root: t.TempDir(), MCPFiles: []string{jsonFile}, CodexDirs: []string{codexDir},
	}).MCP()

	testCases := []struct {
		name string
		view Servers
		want []string
	}{
		{name: "all hosts", view: servers, want: []string{"dart", "nav"}},
		{name: "claude", view: servers.For(HostClaude), want: []string{"nav"}},
		{name: "codex", view: servers.For(HostCodex), want: []string{"dart", "nav"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := testCase.view.Names(); !slices.Equal(got, testCase.want) {
				t.Errorf("Names() = %v, want %v", got, testCase.want)
			}
		})
	}
	if servers.For(HostClaude).Has("dart") {
		t.Error("the Claude view holds a server only Codex configures")
	}
	if srv, ok := servers.For(HostCodex).Get("dart"); !ok || srv.Host != HostCodex {
		t.Errorf("Get(dart) = %+v %v, want host codex", srv, ok)
	}
}

func TestMCP_KeepsTheArgsOfEachHost(t *testing.T) {
	t.Parallel()

	claudeFile := filepath.Join(t.TempDir(), "claude.json")
	writeFile(
		t,
		claudeFile,
		`{"mcpServers":{"lsp":{"command":"agent-lsp","args":["python:ty,server"]}}}`,
	)
	codexDir := t.TempDir()
	writeFile(
		t, filepath.Join(codexDir, "config.toml"),
		"[mcp_servers.lsp]\ncommand = \"agent-lsp\"\nargs = [\"svelte:svelte-ls,--stdio\"]\n",
	)
	servers := New(Inputs{
		Root: t.TempDir(), MCPFiles: []string{claudeFile}, CodexDirs: []string{codexDir},
	}).MCP()
	testCases := []struct {
		name string
		host Host
		want []string
	}{
		{"claude json", HostClaude, []string{"python:ty,server"}},
		{"codex toml", HostCodex, []string{"svelte:svelte-ls,--stdio"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			srv, ok := servers.For(testCase.host).Get("lsp")
			if !ok || !slices.Equal(srv.Args, testCase.want) {
				t.Errorf("Get(lsp) = %+v %v, want args %v", srv, ok, testCase.want)
			}
		})
	}
}
