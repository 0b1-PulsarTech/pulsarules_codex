package rawelement

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"

type settings struct {
	elements []string
	atomsDir string
}

func schema() pass.Schema[settings] {
	const defaultAtomsDir = "src/lib/presentation/atoms"
	return pass.NewSchema(
		pass.Strings(
			ParamElements, "raw elements the atoms wrap; none keeps the analyzer idle", nil,
			func(cfg *settings, value []string) { cfg.elements = value },
		),
		pass.Text(
			ParamAtomsDir, "directory whose components may use the raw elements", defaultAtomsDir,
			func(cfg *settings, value string) { cfg.atomsDir = value },
		),
	)
}
