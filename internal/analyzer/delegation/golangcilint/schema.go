package golangcilint

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	configPath string
	linter     string
}

const ParamLinter = "linter"

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Text(
			ParamConfigPath, "golangci-lint config file; empty lets the tool find its own", "",
			func(cfg *settings, value string) { cfg.configPath = value },
		),
		pass.Text(
			ParamLinter, "linter runner: auto, vxc, or golangci-lint", "auto",
			func(cfg *settings, value string) { cfg.linter = value },
		),
	).Across(func(cfg settings) string {
		switch cfg.linter {
		case "auto", "vxc", "golangci":
			return ""
		default:
			return ParamLinter + ": want auto, vxc, or golangci"
		}
	})
}
