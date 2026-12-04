package steer

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func svelteRow() Row {
	return Row{
		Lang:  searchLanguage(language.Svelte),
		Label: "Svelte",
		Tools: []Tool{
			{
				"find_references",
				"to find where a symbol is used, by file_path and position_pattern",
			},
			{"inspect_symbol", "for a symbol's type"},
		},
		Call:   `{"file_path":"<file>","position_pattern":"@@%s@@"}`,
		Rename: "rename_symbol",
		Refs:   "find_references",
		Note:   "svelte-ls cannot search symbols by name, so name the file and the symbol in a pattern.",
	}
}

func docsTools() []Tool {
	return []Tool{
		{"list-sections", "to list the Svelte documentation sections"},
		{"get-documentation", "to read the sections you need"},
		{"svelte-autofixer", "to check component code before you save it"},
	}
}

func (st *Steerer) docsServer(id language.ID) (string, bool) {
	companion, ok := mcpserver.CompanionFor(id)
	if !ok {
		return "", false
	}
	return st.deps.Env.ServerFor(st.host(), companion.Command)
}

func docsRow(server string) guideRow {
	var out guideRow
	for _, tool := range docsTools() {
		out.Tools = append(out.Tools, guideTool{
			Name: "mcp__" + server + "__" + tool.Name, Use: tool.Use,
		})
	}
	return out
}
