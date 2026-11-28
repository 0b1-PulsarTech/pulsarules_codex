package registry

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/cliexit"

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
	return []entry{
		plain(cliexit.Describe(), GateStatic, cliexit.NewAnalyzer),
	}
}

func strictSpecs() []entry {
	return nil
}

func clonesSpecs() []entry {
	return nil
}
