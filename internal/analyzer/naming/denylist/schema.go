package denylist

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Strings(
			paramTokens, "words no name or path segment may contain; empty is off", nil,
			func(cfg *settings, value []string) { cfg.tokens = value },
		),
		pass.Strings(
			paramAllowedNames, "whole names that stay allowed", nil,
			func(cfg *settings, value []string) { cfg.allowed = value },
		),
	)
}
