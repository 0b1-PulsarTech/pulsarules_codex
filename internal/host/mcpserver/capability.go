package mcpserver

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/language"

type Capability struct {
	Deny []string
	// DenyByName lists tools that carry no file_path, so only their name can deny them.
	DenyByName []string
	Fallback   string
}

const AgentLSP = "agent-lsp"

func untrustedPreviews() []string {
	return []string{
		"preview_edit", "safe_apply_edit", "safe_edit", "simulate_edit",
		"simulate_chain", "evaluate_session", "create_simulation_session", "commit_session",
	}
}

func CapabilityFor(server string, id language.ID) Capability {
	if server != AgentLSP {
		return Capability{}
	}
	fallbacks := map[language.ID]string{
		language.TypeScript: "tsgo --noEmit",
		language.JavaScript: "tsgo --noEmit",
		language.Rust:       "cargo check",
		language.Svelte:     "svelte-check --workspace . --output machine",
	}
	fallback, ok := fallbacks[id]
	if !ok {
		return Capability{}
	}
	var byName []string
	if id == language.Svelte {
		// svelte-ls exits on a workspace symbol request, which both of these send.
		byName = []string{"go_to_symbol", "find_symbol"}
	}
	deny := untrustedPreviews()
	// tsgo publishes nothing after a speculative edit, so previews read an error as none, while
	// get_diagnostics pulls its answer.
	if id != language.TypeScript && id != language.JavaScript {
		deny = append(deny, "get_diagnostics")
	}
	return Capability{Deny: deny, DenyByName: byName, Fallback: fallback}
}

func DiagnosticsFor(id language.ID) string {
	switch id {
	case language.Go:
		return "mcp__gopls__go_diagnostics"
	case language.Dart:
		return "mcp__dart__analyze_files"
	case language.Python, language.TypeScript, language.JavaScript:
		return "mcp__agent-lsp__get_diagnostics"
	}
	return CapabilityFor(AgentLSP, id).Fallback
}
