package steer

import (
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func MayDenyByCapability(tool string) bool {
	rest, found := strings.CutPrefix(tool, "mcp__")
	_, name, hasName := strings.Cut(rest, "__")
	if !found || !hasName {
		return false
	}
	for _, id := range mcpserver.LanguagesServedBy(mcpserver.AgentLSP) {
		capability := mcpserver.CapabilityFor(mcpserver.AgentLSP, id)
		if slices.Contains(capability.Deny, name) || slices.Contains(capability.DenyByName, name) {
			return true
		}
	}
	return false
}

func (st *Steerer) CapabilityDenial(server, tool, file string) (string, error) {
	name, found := strings.CutPrefix(tool, "mcp__"+server+"__")
	if !found || st == nil || st.deps.Env == nil {
		return "", nil
	}
	id := language.ForExtension(filepath.Ext(file)).ID
	capability := mcpserver.CapabilityFor(mcpserver.AgentLSP, id)
	if !slices.Contains(capability.Deny, name) {
		return st.denyByName(server, name)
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

type nameDenialView struct{ Tool, Label, Use string }

func (st *Steerer) denyByName(server, name string) (string, error) {
	for _, id := range mcpserver.LanguagesServedBy(mcpserver.AgentLSP) {
		capability := mcpserver.CapabilityFor(mcpserver.AgentLSP, id)
		if !slices.Contains(capability.DenyByName, name) || !st.servesLanguage(id) ||
			st.deps.Env.PreSearch().ModeFor(id) == hookcfg.ModeOff ||
			st.answersByName(name) {
			continue
		}
		return st.deps.Templates.Render("hooks/capability-deny-symbol.txt.tmpl", nameDenialView{
			Tool: "mcp__" + server + "__" + name, Label: languageLabel(id),
			Use: "mcp__" + server + "__find_references",
		})
	}
	return "", nil
}

func (st *Steerer) answersByName(name string) bool {
	for _, id := range mcpserver.LanguagesServedBy(mcpserver.AgentLSP) {
		capability := mcpserver.CapabilityFor(mcpserver.AgentLSP, id)
		if !slices.Contains(capability.DenyByName, name) && st.deps.Env.HasLanguage(id) &&
			st.servesLanguage(id) {
			return true
		}
	}
	return false
}

func (st *Steerer) servesLanguage(id language.ID) bool {
	prefix := string(id) + ":"
	args := st.deps.Env.ServerArgs(st.host(), mcpserver.AgentLSP)
	return slices.ContainsFunc(
		args,
		func(arg string) bool { return strings.HasPrefix(arg, prefix) },
	)
}

func languageLabel(id language.ID) string {
	for _, row := range Table() {
		if row.Lang.ID == string(id) {
			return row.Label
		}
	}
	return string(id)
}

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
