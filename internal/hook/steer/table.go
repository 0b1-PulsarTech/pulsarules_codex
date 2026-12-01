package steer

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Tool struct{ Name, Use string }

type Row struct {
	Lang    searchintent.Language
	Label   string
	Command string
	Tools   []Tool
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
		if row, ok := byLanguage[id]; ok {
			rows = append(rows, row)
		}
	}
	return rows
}

func searchLanguage(id language.ID) searchintent.Language {
	return searchintent.Language{
		ID: string(id), Exts: language.Extensions(id), Types: []string{string(id)},
	}
}

func rowData() map[language.ID]Row {
	return map[language.ID]Row{
		language.Go: {
			Lang:  searchLanguage(language.Go),
			Label: "Go", Command: "gopls",
			Tools: []Tool{
				{"go_search", "to find a symbol"},
				{"go_symbol_references", "before changing one"},
			},
			Note: "Inside a git worktree gopls answers for the main checkout: pass the main " +
				"checkout's file paths, or fall back to go vet.",
		},
		language.Dart: {
			Lang:  searchLanguage(language.Dart),
			Label: "Dart", Command: "dart",
			Tools: []Tool{
				{"lsp", "with command resolveWorkspaceSymbol and a query to find a symbol"},
				{"analyze_files", "to check what a change broke"},
			},
		},
	}
}
