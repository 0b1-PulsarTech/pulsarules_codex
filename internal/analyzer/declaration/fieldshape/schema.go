package fieldshape

import (
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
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
	paramSkipGeneric      = "skip_generic_pairs"
	paramSkipTagged       = "skip_tagged_shapes"
	paramSkipProjections  = "skip_projection_pairs"
	paramSkipFuncGroups   = "skip_func_groups"
	paramSkipBounds       = "skip_bound_groups"

	paramClusterFindings = "cluster_findings"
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
	skipGeneric      bool
	skipTagged       bool
	skipProjections  bool
	skipFuncGroups   bool
	skipBounds       bool
	clusterFindings  bool
	testSupport      pass.Globs

	mirror mirror.Settings
}

func defaultIgnoredPrefixes() []string { return []string{"want", "got", "expected"} }

func schema() pass.Schema[settings] {
	const defaultMinGroup, defaultMinParallel, defaultMinRepeated = 3, 2, 3
	base := []pass.Field[settings]{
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
		pass.Bool(
			paramSkipGeneric, "skip pairs whose shared fields all have generic names", true,
			func(cfg *settings, value bool) { cfg.skipGeneric = value },
		),
		pass.Bool(
			paramSkipTagged,
			"skip shapes whose fields are mostly struct-tagged, since a format fixes their names",
			true,
			func(cfg *settings, value bool) { cfg.skipTagged = value },
		),
		pass.Bool(
			paramSkipProjections,
			"skip pairs where a shape is named as a projection, such as Deps or Options",
			true,
			func(cfg *settings, value bool) { cfg.skipProjections = value },
		),
		pass.Bool(
			paramSkipFuncGroups, "skip prefix groups whose fields are all functions", true,
			func(cfg *settings, value bool) { cfg.skipFuncGroups = value },
		),
		pass.Bool(
			paramSkipBounds, "skip prefix groups led by max or min, which only name limits", true,
			func(cfg *settings, value bool) { cfg.skipBounds = value },
		),
		pass.Bool(
			paramClusterFindings, "report shapes that repeat each other as one finding per cluster",
			true, func(cfg *settings, value bool) { cfg.clusterFindings = value },
		),
		pass.TestSupport(func(cfg *settings, value pass.Globs) { cfg.testSupport = value }),
	}
	intent := mirror.Fields(func(cfg *settings) *mirror.Settings { return &cfg.mirror })
	return pass.NewSchema(slices.Concat(base, intent)...).Across(invalid)
}

func invalid(cfg settings) string {
	const smallest = 2
	for name, value := range map[string]int{
		paramMinGroup: cfg.groupSize, paramMinParallel: cfg.parallelShared,
		paramMinRepeated: cfg.repeatedShared,
	} {
		if value < smallest {
			return name + ": want " + strconv.Itoa(smallest) + " or more"
		}
	}
	return cfg.mirror.Problem()
}
