package nolint

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
)

type nameVerdict string

const (
	verdictRuns     nameVerdict = "runs"
	verdictOff      nameVerdict = "off"
	verdictUnlisted nameVerdict = "unlisted"
)

type linterSet struct {
	path                 string
	enabled, known       map[string]bool
	disabled             map[string]bool
	isOpenEnded, isV1    bool
	hasUnreadableEnabled bool
}

func (cfg golangciConfig) linterSet(path string) linterSet {
	set := linterSet{
		path: path, enabled: map[string]bool{}, known: map[string]bool{},
		disabled: map[string]bool{},
		isV1:     cfg.Version == "",
		// Under these presets a linter newer than the table may run without being named.
		isOpenEnded: cfg.defaultName() == "all" || cfg.defaultName() == "fast",
		// A v1 preset names a group this table does not carry.
		hasUnreadableEnabled: len(cfg.Linters.Presets) > 0,
	}
	mark := func(into map[string]bool, names []string) {
		for _, name := range names {
			into[set.canonical(name)] = true
		}
	}
	mark(set.known, allLinters())
	mark(set.known, formatters())
	// Under fast a custom linter stays unlisted, as its load mode is not in the config.
	if cfg.defaultName() != "fast" {
		mark(set.known, cfg.customLinters())
	}
	mark(set.enabled, cfg.defaultLinters())
	mark(set.enabled, golangcilint.ForcedLinters())
	mark(set.enabled, cfg.Linters.Enable)
	mark(set.enabled, cfg.Formatters.Enable)
	mark(set.disabled, cfg.Linters.Disable)
	for name := range set.disabled {
		delete(set.enabled, name)
	}
	return set
}

func (set linterSet) canonical(name string) string {
	// Only v1 takes an old name; golangci-lint v2 reports it as unknown and silences nothing.
	if set.isV1 {
		return canonicalLinter(strings.ToLower(name))
	}
	return strings.ToLower(name)
}

func (set linterSet) verdict(name string) nameVerdict {
	canonical := set.canonical(name)
	isRetiredAlias := !set.isV1 && canonical != canonicalLinter(canonical)
	switch {
	case set.enabled[canonical]:
		return verdictRuns
	case set.disabled[canonical], isRetiredAlias:
		return verdictOff
	case set.known[canonical]:
		if set.hasUnreadableEnabled {
			return verdictRuns
		}
		return verdictOff
	case set.isOpenEnded:
		return verdictRuns
	}
	return verdictUnlisted
}

func (cfg golangciConfig) defaultName() string {
	fallback := "standard"
	if cfg.Linters.DisableAll {
		fallback = "none"
	}
	if cfg.Linters.EnableAll {
		fallback = "all"
	}
	return cmp.Or(cfg.Linters.Default, fallback)
}

func (cfg golangciConfig) defaultLinters() []string {
	switch cfg.defaultName() {
	case "none":
		return nil
	case "fast":
		// The config does not say a plugin's load mode, so fast leaves custom linters unknown.
		return fastLinters()
	case "all":
		return append(allLinters(), cfg.customLinters()...)
	}
	return append(standardLinters(), cfg.customLinters()...)
}

func (cfg golangciConfig) customLinters() []string {
	v1 := slices.Collect(maps.Keys(cfg.LintersSettings.Custom))
	return append(slices.Collect(maps.Keys(cfg.Linters.Settings.Custom)), v1...)
}
