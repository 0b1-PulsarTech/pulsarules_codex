package steer

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (st *Steerer) Present() []string {
	if st == nil || st.deps.Env == nil {
		return nil
	}
	cfg := st.deps.Env.PreSearch()
	if !cfg.SteersSubagents() {
		return nil
	}
	var names []string
	for _, row := range Table() {
		id := language.ID(row.Lang.ID)
		if cfg.ModeFor(id) == hookcfg.ModeOff || !st.deps.Env.HasLanguage(id) {
			continue
		}
		server, ok := st.deps.Env.ServerFor(st.host(), row.Command)
		if !ok {
			continue
		}
		names = append(names, row.QualifiedTools(server)...)
	}
	return names
}
