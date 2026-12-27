package antigravity

import (
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcporigin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

const (
	OriginFile      = mcporigin.OriginFileName
	HooksOriginFile = ".pulsarules_hooks_origin.json"
)

type tracked struct {
	file   string
	origin string
}

func (scope Scope) mcpFile() tracked {
	return tracked{file: scope.MCP(), origin: filepath.Join(scope.Root(), OriginFile)}
}

func (scope Scope) hooksFile() tracked {
	return tracked{file: scope.Hooks(), origin: filepath.Join(scope.Root(), HooksOriginFile)}
}

func recordOrigin(target tracked) error {
	state, err := mcporigin.Observe(target.file)
	if err != nil {
		return err
	}
	if err = disk.MakePrivateDir(filepath.Dir(target.origin)); err != nil {
		return err
	}
	return mcporigin.Record(target.origin, state)
}

func settle(doc *jsondoc.Document, target tracked) error {
	return mcporigin.Settle(doc, target.file, target.origin)
}
