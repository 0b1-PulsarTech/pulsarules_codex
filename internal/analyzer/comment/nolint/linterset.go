package nolint

import (
	"cmp"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
)

type linterSet struct {
	path                 string
	enabled, known       map[string]bool
	hasUnreadableEnabled bool
}

func (cfg golangciConfig) linterSet(path string) linterSet {
	set := linterSet{
		path: path, enabled: map[string]bool{}, known: map[string]bool{},
		// A v1 preset names a group this table does not carry.
		hasUnreadableEnabled: len(cfg.Linters.Presets) > 0,
	}
	mark := func(into map[string]bool, names []string) {
		for _, name := range names {
			into[canonicalLinter(strings.ToLower(name))] = true
		}
	}
	mark(set.known, allLinters())
	for _, custom := range []map[string]any{cfg.Linters.Settings.Custom, cfg.LintersSettings.Custom} {
		for name := range custom {
			set.known[strings.ToLower(name)] = true
		}
	}
	mark(set.enabled, cfg.defaultLinters())
	mark(set.enabled, golangcilint.ForcedLinters())
	mark(set.enabled, cfg.Linters.Enable)
	mark(set.enabled, cfg.Formatters.Enable)
	for _, name := range cfg.Linters.Disable {
		delete(set.enabled, canonicalLinter(strings.ToLower(name)))
	}
	return set
}

func (cfg golangciConfig) defaultLinters() []string {
	fallback := "standard"
	if cfg.Linters.DisableAll {
		fallback = "none"
	}
	if cfg.Linters.EnableAll {
		fallback = "all"
	}
	switch cmp.Or(cfg.Linters.Default, fallback) {
	case "none":
		return nil
	case "fast":
		return fastLinters()
	case "all":
		// Custom linters run under "all" too.
		custom := slices.Collect(maps.Keys(cfg.Linters.Settings.Custom))
		return append(allLinters(), custom...)
	}
	return standardLinters()
}
