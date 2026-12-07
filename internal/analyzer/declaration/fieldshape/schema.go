package fieldshape

import (
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	paramMinGroup       = "min_group"
	paramMinParallel    = "min_parallel"
	paramMinRepeated    = "min_repeated"
	paramIgnorePrefixes = "ignore_prefixes"
	paramWireTypes      = "wire_types"
	paramWholeStructs   = "whole_structs"

	paramSkipDependencies = "skip_dependency_pairs"
	paramSkipSameName     = "skip_same_name_pairs"
)

type settings struct {
	groupSize      int
	parallelShared int
	repeatedShared int
	ignorePrefixes []string
	wireTypes      bool
	wholeStructs   bool

	skipDependencies bool
	skipSameName     bool
}

func defaultIgnoredPrefixes() []string { return []string{"want", "got", "expected"} }

func schema() pass.Schema[settings] {
	const defaultMinGroup, defaultMinParallel, defaultMinRepeated = 3, 2, 3
	return pass.NewSchema(
		pass.Int(
			paramMinGroup, "fields sharing a prefix before they are reported as one group",
			defaultMinGroup, func(cfg *settings, value int) { cfg.groupSize = value },
		).PerPath().LoosensWhenRaised(),
		pass.Int(
			paramMinParallel, "typed suffixes two prefixes of one shape must share",
			defaultMinParallel, func(cfg *settings, value int) { cfg.parallelShared = value },
		).LoosensWhenRaised(),
		pass.Int(
			paramMinRepeated, "field names and types two shapes must share to repeat each other",
			defaultMinRepeated, func(cfg *settings, value int) { cfg.repeatedShared = value },
		).LoosensWhenRaised(),
		pass.Strings(
			paramIgnorePrefixes, "leading words that never form a group", defaultIgnoredPrefixes(),
			func(cfg *settings, value []string) { cfg.ignorePrefixes = value },
		),
		pass.Bool(
			paramWireTypes, "also check shapes that mirror an external wire format", false,
			func(cfg *settings, value bool) { cfg.wireTypes = value },
		),
		pass.Bool(
			paramWholeStructs, "also compare whole shapes with each other", true,
			func(cfg *settings, value bool) { cfg.wholeStructs = value },
		),
		pass.Bool(
			paramSkipDependencies, "skip pairs whose shared fields are all dependencies", true,
			func(cfg *settings, value bool) { cfg.skipDependencies = value },
		),
		pass.Bool(
			paramSkipSameName, "skip pairs of same-named shapes in different packages", true,
			func(cfg *settings, value bool) { cfg.skipSameName = value },
		),
	).Across(atLeastTwo)
}

func atLeastTwo(cfg settings) string {
	const smallest = 2
	for name, value := range map[string]int{
		paramMinGroup: cfg.groupSize, paramMinParallel: cfg.parallelShared,
		paramMinRepeated: cfg.repeatedShared,
	} {
		if value < smallest {
			return name + ": want " + strconv.Itoa(smallest) + " or more"
		}
	}
	return ""
}
