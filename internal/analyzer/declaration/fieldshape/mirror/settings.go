package mirror

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/layerrole"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ParamSkipConverted   = "skip_converted_pairs"
	ParamSkipPort        = "skip_port_pairs"
	ParamSkipLayer       = "skip_layer_pairs"
	ParamSkipBoundary    = "skip_boundary_pairs"
	ParamSkipBookkeeping = "skip_bookkeeping_pairs"
	ParamSkipRoleSuffix  = "skip_role_suffix_pairs"

	ParamSkipComponentProps = "skip_component_props_pairs"
	ParamMirrorSuffixes     = "mirror_suffixes"
	ParamBookkeeping        = "bookkeeping_fields"
	ParamLayerRoles         = "layer_roles"

	ParamBookkeepingGroups = "bookkeeping_groups"
	ParamMinBookkeeping    = "min_bookkeeping_members"
)

type Settings struct {
	SkipConverted      bool
	SkipPort           bool
	SkipLayer          bool
	SkipBoundary       bool
	SkipBookkeeping    bool
	SkipRoleSuffix     bool
	SkipComponentProps bool
	BookkeepingGroups  bool
	Suffixes           []string
	Bookkeeping        []string
	LayerRoles         []string
	MinBookkeeping     int
}

type toggle struct {
	name  string
	about string
	set   func(*Settings, bool)
}

type listing struct {
	name    string
	about   string
	initial []string
	set     func(*Settings, []string)
}

func toggles() []toggle {
	return []toggle{
		{
			ParamSkipConverted, "skip pairs that some function converts one into the other",
			func(cfg *Settings, value bool) { cfg.SkipConverted = value },
		},
		{
			ParamSkipPort, "skip pairs where one shape is a port type declared in its own package",
			func(cfg *Settings, value bool) { cfg.SkipPort = value },
		},
		{
			ParamSkipLayer, "skip pairs whose packages sit in different layers",
			func(cfg *Settings, value bool) { cfg.SkipLayer = value },
		},
		{
			ParamSkipBoundary, "skip pairs of a domain shape and an infra or transport shape",
			func(cfg *Settings, value bool) { cfg.SkipBoundary = value },
		},
		{
			ParamSkipBookkeeping,
			"skip pairs that share fewer than min_repeated non-bookkeeping fields",
			func(cfg *Settings, value bool) { cfg.SkipBookkeeping = value },
		},
		{
			ParamSkipRoleSuffix, "skip pairs where one name is the other plus a role suffix",
			func(cfg *Settings, value bool) { cfg.SkipRoleSuffix = value },
		},
		{
			ParamSkipComponentProps, "skip pairs of Svelte component Props types",
			func(cfg *Settings, value bool) { cfg.SkipComponentProps = value },
		},
		{
			ParamBookkeepingGroups, "report one finding for a bookkeeping field set per module",
			func(cfg *Settings, value bool) { cfg.BookkeepingGroups = value },
		},
	}
}

func listings() []listing {
	return []listing{
		{
			ParamMirrorSuffixes, "name endings that mark a mirror of another shape",
			strings.Fields("Row Draft Input Output Request Response Fact Event Credential " +
				"Config Deps Dependencies Write Record DTO Payload Patch Dispatch Params Options"),
			func(cfg *Settings, value []string) { cfg.Suffixes = value },
		},
		{
			ParamBookkeeping, "lowercase field names that record bookkeeping, not domain data",
			strings.Fields("createdat updatedat deletedat createdby updatedby deletedby"),
			func(cfg *Settings, value []string) { cfg.Bookkeeping = value },
		},
		{
			ParamLayerRoles, "role=seg1,seg2 entries that override the path layer table", nil,
			func(cfg *Settings, value []string) { cfg.LayerRoles = value },
		},
	}
}

func Fields[Config any](at func(*Config) *Settings) []pass.Field[Config] {
	toggled, listed := toggles(), listings()
	fields := make([]pass.Field[Config], 0, len(toggled)+len(listed))
	for _, item := range toggled {
		fields = append(fields, pass.Bool(
			item.name, item.about, true, func(cfg *Config, value bool) { item.set(at(cfg), value) },
		))
	}
	for _, item := range listed {
		fields = append(fields, pass.Strings(
			item.name, item.about, item.initial,
			func(cfg *Config, value []string) { item.set(at(cfg), value) },
		))
	}
	const defaultMinBookkeeping = 3
	return append(fields, pass.Int(
		ParamMinBookkeeping, "shapes of one module that must repeat a bookkeeping field set",
		defaultMinBookkeeping,
		func(cfg *Config, value int) { at(cfg).MinBookkeeping = value },
	).LoosensWhenRaised())
}

func (cfg Settings) Table() layerrole.Table {
	table, _ := layerrole.Override(layerrole.Default(), cfg.LayerRoles)
	return table
}

func (cfg Settings) configuredTable() layerrole.Table {
	empty := layerrole.Default()
	for idx := range empty {
		empty[idx].Patterns = nil
	}
	table, _ := layerrole.Override(empty, cfg.LayerRoles)
	return table
}

func (cfg Settings) Problem() string {
	_, problems := layerrole.Override(layerrole.Default(), cfg.LayerRoles)
	if len(problems) == 0 {
		return ""
	}
	return ParamLayerRoles + ": " + problems[0]
}
