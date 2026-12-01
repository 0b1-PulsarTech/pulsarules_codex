package projectfacts

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"

func (res *Resolver) Hooks() hookcfg.Entry {
	if res.in.Config == nil {
		return hookcfg.Entry{}
	}
	return res.in.Config.Hooks
}
