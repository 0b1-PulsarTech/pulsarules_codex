package mcpserver

func catalogue() map[string]Server {
	return map[string]Server{
		"gopls": {
			Name: "gopls", Command: "gopls", Args: []string{"mcp"}, AlwaysLoad: true,
			Pin: Pinned{
				Binary: "gopls", Version: "v0.24.0", Probe: ProbeBuildInfo,
				Install: "go install golang.org/x/tools/gopls@{version}",
			},
		},
		svelteServer: svelteDocs(),
		"dart": {
			Name: "dart", Command: "dart", Args: []string{"mcp-server"}, AlwaysLoad: true,
			Pin: Pinned{Binary: "dart"},
		},
		"agent-lsp": {
			Name: "agent-lsp", Command: "agent-lsp", AlwaysLoad: true,
			Pin: Pinned{
				Binary:  "agent-lsp",
				Version: "v0.24.7",
				Floor:   "v0.24.0",
				Probe:   ProbeBuildInfo,
				Install: "go install github.com/blackwell-systems/agent-lsp/cmd/agent-lsp@{version}",
			},
		},
	}
}
