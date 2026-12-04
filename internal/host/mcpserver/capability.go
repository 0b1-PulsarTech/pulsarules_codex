package mcpserver

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/language"

type Capability struct {
	Deny     []string
	Fallback string
}

const AgentLSP = "agent-lsp"

func untrustedDiagnostics() []string {
	return []string{
		"get_diagnostics", "preview_edit", "safe_apply_edit", "safe_edit", "simulate_edit",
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
	}
	fallback, ok := fallbacks[id]
	if !ok {
		return Capability{}
	}
	return Capability{Deny: untrustedDiagnostics(), Fallback: fallback}
}

func DiagnosticsFor(id language.ID) string {
	switch id {
	case language.Go:
		return "mcp__gopls__go_diagnostics"
	case language.Dart:
		return "mcp__dart__analyze_files"
	case language.Python:
		return "mcp__agent-lsp__get_diagnostics"
	}
	return CapabilityFor(AgentLSP, id).Fallback
}
