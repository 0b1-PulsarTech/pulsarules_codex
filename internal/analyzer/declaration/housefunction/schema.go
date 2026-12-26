package housefunction

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/banlist"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	homes []banlist.Entry
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Opaque(
			paramHomes,
			"home globs whose exported functions may not be redeclared, each a glob or a "+
				"{home, message, allow, files} map; empty is off",
			"none",
			decodeHomes,
			func(cfg *settings, value []banlist.Entry) { cfg.homes = value },
		),
	)
}

func decodeHomes(raw any) ([]banlist.Entry, string) {
	const keyHome = "home"
	return banlist.Decode(raw, keyHome)
}
