package steer

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type guideTool struct{ Name, Use string }

type guideRow struct {
	Label  string
	Tools  []guideTool
	Rename string
	Check  string
}

type guideView struct {
	Rows   []guideRow
	Select string
}

func (st *Steerer) SessionGuide() (string, error) {
	if st == nil || st.deps.Env == nil {
		return "", nil
	}
	return st.guide()
}

func (st *Steerer) SubagentGuide() (string, error) {
	if st == nil || st.deps.Env == nil || !st.deps.Env.PreSearch().SteersSubagents() {
		return "", nil
	}
	return st.guide()
}

func (st *Steerer) guide() (string, error) {
	var listing guideView
	var deferred []string
	cfg := st.deps.Env.PreSearch()
	for _, row := range Table() {
		id := language.ID(row.Lang.ID)
		if cfg.ModeFor(id) == hookcfg.ModeOff || !st.deps.Env.HasLanguage(id) {
			continue
		}
		server, ok := st.wiredServer(row, id)
		docs, hasDocs := st.docsServer(id)
		if !ok && !hasDocs {
			continue
		}
		out := guideRow{Label: row.Label}
		if ok {
			out = guideRowFor(row, id, server)
		}
		if hasDocs {
			out.Tools = append(out.Tools, docsRow(docs).Tools...)
		}
		listing.Rows = append(listing.Rows, out)
		if ok && st.deps.Env.Deferred(st.host(), row.Command) {
			deferred = append(deferred, row.QualifiedTools(server)...)
		}
	}
	if len(listing.Rows) == 0 {
		return "", nil
	}
	// Codex has no deferred tool loader, so only Claude is told to load the tools first.
	if !st.deps.Codex {
		listing.Select = strings.Join(deferred, ",")
	}
	return st.deps.Templates.Render("hooks/steer-guide.txt.tmpl", listing)
}

func (st *Steerer) wiredServer(row Row, id language.ID) (string, bool) {
	server, ok := st.deps.Env.ServerFor(st.host(), row.Command)
	if row.Command == mcpserver.AgentLSP && ok && !st.servesLanguage(id) &&
		len(st.deps.Env.ServerArgs(st.host(), row.Command)) > 0 {
		return "", false
	}
	return server, ok
}

func guideRowFor(row Row, id language.ID, server string) guideRow {
	out := guideRow{Label: row.Label, Check: Check(id, server)}
	for idx, name := range row.QualifiedTools(server) {
		out.Tools = append(out.Tools, guideTool{Name: name, Use: row.Tools[idx].Use})
		if name == out.Check {
			out.Check = ""
		}
	}
	if row.Rename != "" {
		out.Rename = "mcp__" + server + "__" + row.Rename
	}
	return out
}

func Check(id language.ID, server string) string {
	diagnostics := mcpserver.DiagnosticsFor(id)
	managed, found := mcpserver.ServerFor(id)
	if !found {
		return diagnostics
	}
	rest, isTool := strings.CutPrefix(diagnostics, "mcp__"+managed.Name+"__")
	if !isTool {
		return diagnostics
	}
	return "mcp__" + server + "__" + rest
}
