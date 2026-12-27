package config

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func recommendedAnalyzers() map[string]pass.AnalyzerConfig {
	return map[string]pass.AnalyzerConfig{
		// Most open maps in existing code sit at an I/O edge, so only strict judges them.
		"loose-dict": {Enabled: false},
	}
}
