package fieldshape

import (
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	paramMinGroup       = "min_group"
	paramMinParallel    = "min_parallel"
	paramIgnorePrefixes = "ignore_prefixes"
	paramWireTypes      = "wire_types"
)

type settings struct {
	minGroup       int
	minParallel    int
	ignorePrefixes []string
	wireTypes      bool
}

func defaultIgnoredPrefixes() []string { return []string{"want", "got", "expected"} }

func schema() pass.Schema[settings] {
	const defaultMinGroup, defaultMinParallel = 3, 2
	return pass.NewSchema(
		pass.Int(
			paramMinGroup, "fields sharing a prefix before they are reported as one group",
			defaultMinGroup, func(cfg *settings, value int) { cfg.minGroup = value },
		).PerPath().LoosensWhenRaised(),
		pass.Int(
			paramMinParallel, "typed suffixes two prefixes of one shape must share",
			defaultMinParallel, func(cfg *settings, value int) { cfg.minParallel = value },
		).LoosensWhenRaised(),
		pass.Strings(
			paramIgnorePrefixes, "leading words that never form a group", defaultIgnoredPrefixes(),
			func(cfg *settings, value []string) { cfg.ignorePrefixes = value },
		),
		pass.Bool(
			paramWireTypes, "also check shapes that mirror an external wire format", false,
			func(cfg *settings, value bool) { cfg.wireTypes = value },
		),
	).Across(atLeastTwo)
}

func atLeastTwo(cfg settings) string {
	const smallest = 2
	for name, value := range map[string]int{
		paramMinGroup: cfg.minGroup, paramMinParallel: cfg.minParallel,
	} {
		if value < smallest {
			return name + ": want " + strconv.Itoa(smallest) + " or more"
		}
	}
	return ""
}
