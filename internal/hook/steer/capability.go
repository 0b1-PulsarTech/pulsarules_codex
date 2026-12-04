package steer

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (st *Steerer) CapabilityDenial(server, tool, file string) (string, error) {
	const agentLSP = "agent-lsp"
	name, found := strings.CutPrefix(tool, "mcp__"+server+"__")
	if !found || st == nil || st.deps.Env == nil {
		return "", nil
	}
	id := language.ForExtension(filepath.Ext(file)).ID
	capability := mcpserver.CapabilityFor(agentLSP, id)
	if !slices.Contains(capability.Deny, name) {
		return "", nil
	}
	if st.deps.Env.PreSearch().ModeFor(id) == hookcfg.ModeOff {
		return "", nil
	}
	for _, row := range Table() {
		if row.Lang.ID == string(id) {
			return st.deps.Templates.Render("hooks/capability-deny.txt.tmpl", capabilityView{
				Tool: tool, Label: row.Label, Fallback: capability.Fallback,
			})
		}
	}
	return "", nil
}

type capabilityView struct{ Tool, Label, Fallback string }

func (st *Steerer) CheckText(id language.ID) (string, error) {
	row, server, ok := st.Active(id)
	if !ok {
		return "", nil
	}
	view := checkView{Label: row.Label, Check: Check(id, server)}
	if docs, hasDocs := st.docsServer(id); hasDocs {
		view.Also = "mcp__" + docs + "__svelte-autofixer"
	}
	return st.deps.Templates.Render("hooks/post-edit-diagnostics.txt.tmpl", view)
}

type checkView struct{ Label, Check, Also string }
