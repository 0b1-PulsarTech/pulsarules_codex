package registry

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/sqlfile/migrationdml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/transport/grpccode"
)

func historySpecs() []entry {
	return nil
}

func toolingSpecs() []entry {
	return nil
}

func infraSpecs() []entry {
	return []entry{
		plain(grpccode.Describe(), GateStatic, grpccode.NewAnalyzer),
		plain(migrationdml.Describe(), GateStatic, migrationdml.NewAnalyzer),
	}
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
