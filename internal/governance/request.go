package governance

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type FileSet int

const (
	FileSetChanged FileSet = iota
	FileSetAll
	FileSetEdited
)

type Origin = pass.Origin

type ModuleScope = pass.ModuleScope

const (
	OriginCLI  = pass.OriginCLI
	OriginHook = pass.OriginHook
)

type Request struct {
	Scope     Scope
	Status    *vcs.Status
	Files     FileSet
	CommitMsg string
	Range     string
	Modules   ModuleScope
	Lines     *vcs.ChangedLines
	Origin    Origin
	Gaps      []string
	Reminders bool
}
