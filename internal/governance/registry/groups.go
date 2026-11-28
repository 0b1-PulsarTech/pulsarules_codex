package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/nolint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/siblingreplace"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/version"
)

func historySpecs() []entry {
	return nil
}

func toolingSpecs() []entry {
	return []entry{
		plain(version.Describe(), GateStatic, version.NewAnalyzer),
		plain(nolint.Describe(), GateStatic, nolint.NewAnalyzer),
		plain(siblingreplace.Describe(), GateArch, siblingreplace.NewAnalyzer),
	}
}

func infraSpecs() []entry {
	return nil
}

func repoSpecs() []entry {
	return nil
}

func layoutSpecs() []entry {
	return nil
}

func cliSpecs() []entry {
	return nil
}

func strictSpecs() []entry {
	return nil
}

func clonesSpecs() []entry {
	return nil
}
