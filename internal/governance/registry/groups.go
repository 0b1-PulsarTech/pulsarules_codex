package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/cliexit"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/comment/nolint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/commitorder"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/commitsize"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/duplication/clone"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/siblingreplace"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/gomodfile/version"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/naming/typecollision"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func historySpecs() []entry {
	return []entry{
		viaDeps(commitsize.Describe(), GateStatic, func(deps Deps) pass.Analyzer {
			return commitsize.NewAnalyzer(deps.Repo, deps.History)
		}),
		viaDeps(commitorder.Describe(), GateHistory, func(deps Deps) pass.Analyzer {
			return commitorder.NewAnalyzer(deps.Repo, deps.History)
		}),
	}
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
	return []entry{
		plain(cliexit.Describe(), GateStatic, cliexit.NewAnalyzer),
	}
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
