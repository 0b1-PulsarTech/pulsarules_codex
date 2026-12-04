package antigravity

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

const (
	OriginFile      = ".pulsarules_mcp_origin.json"
	HooksOriginFile = ".pulsarules_hooks_origin.json"
)

type origin struct {
	Created  bool   `json:"created"`
	Original []byte `json:"original,omitempty"`
}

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
	if _, err := os.Stat(target.origin); err == nil {
		return nil
	}
	raw, err := disk.ReadOptional(target.file)
	if err != nil {
		return fmt.Errorf("read %q: %w", target.file, err)
	}
	body, err := json.Marshal(origin{Created: raw == nil, Original: raw})
	if err != nil {
		return fmt.Errorf("marshal origin: %w", err)
	}
	if err = makeDir(filepath.Dir(target.origin)); err != nil {
		return err
	}
	return disk.WriteFileAtomic(target.origin, body, disk.ModeFilePrivate)
}

func readOrigin(target tracked) (recorded origin, found bool) {
	raw, err := disk.ReadOptional(target.origin)
	if err != nil || raw == nil {
		return origin{}, false
	}
	if err = json.Unmarshal(raw, &recorded); err != nil {
		return origin{}, false
	}
	return recorded, true
}

func settle(doc *jsondoc.Document, target tracked) error {
	recorded, found := readOrigin(target)
	restore := found && !recorded.Created &&
		(doc.Len() == 0 || doc.Matches(recorded.Original))
	switch {
	case restore:
		if err := disk.WriteFileAtomic(
			target.file, recorded.Original, disk.ModeFilePrivate,
		); err != nil {
			return fmt.Errorf("restore %q: %w", target.file, err)
		}
	case found && recorded.Created && doc.Len() == 0:
		if err := os.Remove(target.file); err != nil {
			return fmt.Errorf("remove %q: %w", target.file, err)
		}
	default:
		if err := doc.Save(); err != nil {
			return fmt.Errorf("save %q: %w", target.file, err)
		}
	}
	if err := os.Remove(target.origin); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove origin record: %w", err)
	}
	return nil
}
