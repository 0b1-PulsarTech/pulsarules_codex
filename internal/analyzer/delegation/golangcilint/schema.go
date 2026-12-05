package golangcilint

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	configPath string
}

func schema() pass.Schema[settings] {
	return pass.NewSchema(
		pass.Text(
			ParamConfigPath, "golangci-lint config file; empty lets the tool find its own", "",
			func(cfg *settings, value string) { cfg.configPath = value },
		),
	)
}
