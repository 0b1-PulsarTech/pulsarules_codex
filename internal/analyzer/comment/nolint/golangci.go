package nolint

import (
	"cmp"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

type customLinters struct {
	Custom map[string]any `toml:"custom" yaml:"custom"`
}

type golangciLinters struct {
	Default    string        `toml:"default"     yaml:"default"`
	Enable     []string      `toml:"enable"      yaml:"enable"`
	Disable    []string      `toml:"disable"     yaml:"disable"`
	EnableAll  bool          `toml:"enable-all"  yaml:"enable-all"`
	DisableAll bool          `toml:"disable-all" yaml:"disable-all"`
	Presets    []string      `toml:"presets"     yaml:"presets"`
	Settings   customLinters `toml:"settings"    yaml:"settings"`
}

type golangciFormatters struct {
	Enable []string `toml:"enable" yaml:"enable"`
}

type golangciConfig struct {
	Linters         golangciLinters    `toml:"linters"          yaml:"linters"`
	Formatters      golangciFormatters `toml:"formatters"       yaml:"formatters"`
	LintersSettings customLinters      `toml:"linters-settings" yaml:"linters-settings"`
}

type linterSet struct {
	path                 string
	enabled, known       map[string]bool
	hasUnreadableEnabled bool
}

func readLinterSet(projectDir, configured string) (linterSet, error) {
	path := golangcilint.ConfigPath(projectDir, configured)
	if path == "" {
		return linterSet{}, nil
	}
	//nolint:gosec // path is the analyzed project's own linter config.
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return linterSet{}, nil
	}
	if err != nil {
		return linterSet{}, fmt.Errorf("read golangci-lint config: %w", err)
	}
	var cfg golangciConfig
	if filepath.Ext(path) == ".toml" {
		err = toml.Unmarshal(raw, &cfg)
	} else {
		err = safeyaml.Unmarshal(raw, &cfg)
	}
	if err != nil {
		return linterSet{}, fmt.Errorf("decode golangci-lint config: %w", err)
	}
	if relative, relErr := filepath.Rel(projectDir, path); relErr == nil {
		path = relative
	}
	return cfg.linterSet(filepath.ToSlash(path)), nil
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
