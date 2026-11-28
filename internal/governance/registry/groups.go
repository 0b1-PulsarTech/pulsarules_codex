package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/duplication/clone"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/typecollision"
)

func historySpecs() []entry {
	return nil
}

func toolingSpecs() []entry {
	return nil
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
	return []entry{
		plain(clone.Describe(), GateArch, clone.NewAnalyzer),
		plain(typecollision.Describe(), GateArch, typecollision.NewAnalyzer),
	}
}
