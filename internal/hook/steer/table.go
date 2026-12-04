package steer

import (
	"cmp"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Tool struct{ Name, Use string }

type Row struct {
	Lang    searchintent.Language
	Label   string
	Command string
	Tools   []Tool
	Call    string
	Rename  string
	Refs    string
	Note    string
}

func (row Row) QualifiedTools(server string) []string {
	names := make([]string, 0, len(row.Tools))
	for _, tool := range row.Tools {
		names = append(names, "mcp__"+server+"__"+tool.Name)
	}
	return names
}

func Table() []Row {
	// hookcfg owns which languages are steered; a language without a row is skipped here.
	byLanguage := rowData()
	steered := hookcfg.Steered()
	rows := make([]Row, 0, len(steered))
	for _, id := range steered {
		row, ok := byLanguage[id]
		server, managed := mcpserver.ServerFor(id)
		if ok && managed {
			row.Command = server.Command
			rows = append(rows, row)
		}
	}
	return rows
}

func searchLanguage(id language.ID, aliases ...string) searchintent.Language {
	return searchintent.Language{
		ID: string(
			id,
		),
		Exts:  language.Extensions(id),
		Types: append([]string{string(id)}, aliases...),
	}
}

func rowData() map[language.ID]Row {
	rows := map[language.ID]Row{
		language.Go: {
			Lang:  searchLanguage(language.Go),
			Label: "Go",
			Tools: []Tool{
				{"go_search", "to find a symbol"},
				{"go_symbol_references", "before changing one"},
			},
			Call:   `{"query":%q}`,
			Rename: "go_rename_symbol",
			Refs:   "go_symbol_references",
			Note: "Inside a git worktree gopls answers for the main checkout: pass the main " +
				"checkout's file paths, or fall back to go vet.",
		},
		language.Dart: {
			Lang:  searchLanguage(language.Dart),
			Label: "Dart",
			Tools: []Tool{
				{"lsp", "with command resolveWorkspaceSymbol and a query to find a symbol"},
				{"analyze_files", "to check what a change broke"},
			},
			Call: `{"command":"resolveWorkspaceSymbol","query":%q}`,
		},
	}
	for _, id := range mcpserver.Languages() {
		if server, ok := mcpserver.ServerFor(id); ok && server.Name == "agent-lsp" {
			rows[id] = agentLSPRow(id)
		}
	}
	return rows
}

func agentLSPRow(id language.ID) Row {
	labels := map[language.ID]string{
		language.Python: "Python", language.TypeScript: "TypeScript",
		language.JavaScript: "JavaScript", language.Rust: "Rust",
	}
	aliases := map[language.ID][]string{
		language.Python: {"py"}, language.TypeScript: {"ts"}, language.JavaScript: {"js"},
	}
	if id == language.Svelte {
		return svelteRow()
	}
	return Row{
		Lang:  searchLanguage(id, aliases[id]...),
		Label: cmp.Or(labels[id], string(id)),
		Tools: []Tool{
			{"find_symbol", "to find a symbol"},
			{"find_references", "before changing one"},
		},
		Call:   `{"query":%q}`,
		Rename: "rename_symbol",
		Refs:   "find_references",
	}
}
