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

const OriginFile = ".pulsarules_mcp_origin.json"

type origin struct {
	Created  bool   `json:"created"`
	Original []byte `json:"original,omitempty"`
}

func originPath(scope Scope) string {
	return filepath.Join(scope.Root(), OriginFile)
}

func recordOrigin(scope Scope) error {
	if _, err := os.Stat(originPath(scope)); err == nil {
		return nil
	}
	raw, err := disk.ReadOptional(scope.MCP())
	if err != nil {
		return fmt.Errorf("read %q: %w", scope.MCP(), err)
	}
	body, err := json.Marshal(origin{Created: raw == nil, Original: raw})
	if err != nil {
		return fmt.Errorf("marshal mcp origin: %w", err)
	}
	if err = makeDir(scope.Root()); err != nil {
		return err
	}
	return disk.WriteFileAtomic(originPath(scope), body, disk.ModeFilePrivate)
}

func readOrigin(scope Scope) (recorded origin, found bool) {
	raw, err := disk.ReadOptional(originPath(scope))
	if err != nil || raw == nil {
		return origin{}, false
	}
	if err = json.Unmarshal(raw, &recorded); err != nil {
		return origin{}, false
	}
	return recorded, true
}

func settle(doc *jsondoc.Document, scope Scope) error {
	recorded, found := readOrigin(scope)
	restore := found && !recorded.Created &&
		(doc.Len() == 0 || doc.Matches(recorded.Original))
	switch {
	case restore:
		if err := disk.WriteFileAtomic(
			scope.MCP(), recorded.Original, disk.ModeFilePrivate,
		); err != nil {
			return fmt.Errorf("restore %q: %w", scope.MCP(), err)
		}
	case found && recorded.Created && doc.Len() == 0:
		if err := os.Remove(scope.MCP()); err != nil {
			return fmt.Errorf("remove %q: %w", scope.MCP(), err)
		}
	default:
		if err := doc.Save(); err != nil {
			return fmt.Errorf("save %q: %w", scope.MCP(), err)
		}
	}
	if err := os.Remove(originPath(scope)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove mcp origin: %w", err)
	}
	return nil
}
