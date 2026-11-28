package formatdrift

import (
	"cmp"

	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type golangciFile struct {
	Formatters struct {
		Settings struct {
			Golines struct {
				MaxLen int `yaml:"max-len"`
			} `yaml:"golines"`
		} `yaml:"settings"`
	} `yaml:"formatters"`
	Linters struct {
		Settings struct {
			Lll struct {
				LineLength int `yaml:"line-length"`
			} `yaml:"lll"`
		} `yaml:"settings"`
	} `yaml:"linters"`
	LintersSettings struct {
		Lll struct {
			LineLength int `yaml:"line-length"`
		} `yaml:"lll"`
	} `yaml:"linters-settings"`
}

func golangciMaxLen(files source.Provider) int {
	if files == nil {
		return 0
	}
	for _, name := range []string{".golangci.yml", ".golangci.yaml"} {
		content, ok := files.Read(name)
		if !ok {
			continue
		}
		var cfg golangciFile
		if err := yaml.Unmarshal(content, &cfg); err != nil {
			return 0
		}
		return cmp.Or(
			cfg.Formatters.Settings.Golines.MaxLen,
			cfg.Linters.Settings.Lll.LineLength,
			cfg.LintersSettings.Lll.LineLength,
		)
	}
	return 0
}
