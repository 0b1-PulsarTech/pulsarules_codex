package nolint

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/safeyaml"
)

var errVXCSection = errors.New("holds a vxc.yml lint section")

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
	Version         string             `toml:"version"          yaml:"version"`
	Lint            any                `toml:"lint"             yaml:"lint"`
	Linters         golangciLinters    `toml:"linters"          yaml:"linters"`
	Formatters      golangciFormatters `toml:"formatters"       yaml:"formatters"`
	LintersSettings customLinters      `toml:"linters-settings" yaml:"linters-settings"`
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
	if cfg.Lint != nil {
		return linterSet{}, fmt.Errorf("%s %w", filepath.ToSlash(path), errVXCSection)
	}
	return cfg.linterSet(filepath.ToSlash(path)), nil
}
