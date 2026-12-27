package lintconfig

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type SchemaLookup func(analyzerID string) (pass.ParamSchema, bool)

type SeverityLookup func(analyzerID string) (finding.Severity, bool)

type stagedReader interface {
	StagedNumstat() ([]vcs.NumstatEntry, error)
	IsMerging() (bool, error)
	Blob(side vcs.Side, path string) (string, error)
}
