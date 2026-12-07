package config

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/fieldshape/mirror"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func strictFieldShape() pass.AnalyzerConfig {
	return pass.AnalyzerConfig{Enabled: true, Params: map[string]any{
		mirror.ParamSkipConverted:      false,
		mirror.ParamSkipPort:           false,
		mirror.ParamSkipLayer:          false,
		mirror.ParamSkipBookkeeping:    false,
		mirror.ParamSkipRoleSuffix:     false,
		mirror.ParamSkipComponentProps: false,
	}}
}
