package steer

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/searchintent"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/templates"
)

type Deps struct {
	Env       Env
	Codex     bool
	Templates templates.Set
	Which     func(binary string) bool
}

type Steerer struct{ deps Deps }

func New(deps Deps) *Steerer { return &Steerer{deps: deps} }

type Decision struct {
	Row         Row
	Server      string
	Deny        bool
	Fingerprint string
	Symbol      string
	Worktree    string
	Blind       string
}

func (st *Steerer) Frequency() hookcfg.Frequency {
	if st == nil || st.deps.Env == nil {
		return hookcfg.FrequencyOncePerAgent
	}
	return st.deps.Env.PreSearch().FrequencyOrDefault()
}

func (st *Steerer) Decide(req searchintent.Request, agent string) (Decision, bool) {
	if st == nil || st.deps.Env == nil {
		return Decision{}, false
	}
	cfg := st.deps.Env.PreSearch()
	if agent != "" && !cfg.SteersSubagents() {
		return Decision{}, false
	}
	table := Table()
	intent, ok := searchintent.Classify(req, scope{env: st.deps.Env, table: table})
	if !ok {
		return Decision{}, false
	}
	return st.decide(table, intent, cfg)
}

func (st *Steerer) decide(
	table []Row, intent searchintent.Intent, cfg hookcfg.PreSearch,
) (Decision, bool) {
	id := language.ID(intent.Language)
	mode := cfg.ModeFor(id)
	if mode == hookcfg.ModeOff || !st.deps.Env.HasLanguage(id) {
		return Decision{}, false
	}
	for _, row := range table {
		if row.Lang.ID != intent.Language {
			continue
		}
		server, ok := st.wiredServer(row, id)
		deny := mode == hookcfg.ModeDeny && intent.Explicit && !intent.Find
		dec := Decision{
			Row: row, Server: server, Deny: deny,
			Fingerprint: intent.Fingerprint, Symbol: intent.Symbol,
		}
		if _, hasCLI := cliFor(row, ""); hasCLI {
			dec = st.inWorktree(dec, strings.Split(intent.Targets, "\n"))
		}
		return dec, ok
	}
	return Decision{}, false
}

func (st *Steerer) inWorktree(dec Decision, targets []string) Decision {
	dir := st.linkedWorktree(targets)
	if dir == "" {
		return dec
	}
	if !st.which(dec.Row.CLI) {
		// Without the CLI there is no better answer, so a deny would only block.
		dec.Deny, dec.Blind = false, dir
		return dec
	}
	dec.Worktree = dir
	return dec
}

func (st *Steerer) host() projectfacts.Host {
	if st.deps.Codex {
		return projectfacts.HostCodex
	}
	return projectfacts.HostClaude
}

type scope struct {
	env   Env
	table []Row
}

func (sc scope) Languages() []searchintent.Language {
	langs := make([]searchintent.Language, 0, len(sc.table))
	for _, row := range sc.table {
		langs = append(langs, row.Lang)
	}
	return langs
}

func (sc scope) Resolve(cwd, target string) (string, bool) {
	if linked, ok := sc.env.Worktree(cwd, target); ok {
		return linked.Rel, true
	}
	return sc.env.Resolve(cwd, target)
}

func (sc scope) NearestLanguage(rel string) (string, bool) {
	ids := make([]string, 0, len(sc.table))
	for _, row := range sc.table {
		ids = append(ids, row.Lang.ID)
	}
	return sc.env.NearestLanguage(rel, ids)
}
