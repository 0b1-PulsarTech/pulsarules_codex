package typecollision

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/rolesuffix"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type settings struct {
	allow       []string
	minPackages int
	suffixes    []string
}

func schema() pass.Schema[settings] {
	const defaultMinPackages = 3
	return pass.NewSchema(
		pass.Strings(
			paramAllow, "type names that may repeat across packages", nil,
			func(cfg *settings, value []string) { cfg.allow = value },
		),
		pass.Count(
			paramMinPackages, "packages that must declare a name to flag it; 0 is off",
			defaultMinPackages,
			func(cfg *settings, value int) { cfg.minPackages = value },
		).LoosensWhenRaised().ZeroDisables(),
		pass.Strings(
			paramSuffixes, "role suffixes that make a type name a collision candidate",
			rolesuffix.Default(),
			func(cfg *settings, value []string) { cfg.suffixes = value },
		),
	).Across(func(cfg settings) string {
		if cfg.minPackages == 1 {
			return paramMinPackages + ": must be 0 or at least 2"
		}
		return ""
	})
}
