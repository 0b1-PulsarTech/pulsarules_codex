package mcporigin

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

const OriginFileName = ".pulsarules_mcp_origin.json"

type State struct {
	Created  bool   `json:"created"`
	Original []byte `json:"original,omitempty"`
}

func Observe(mcpPath string) (State, error) {
	raw, err := disk.ReadOptional(mcpPath)
	if err != nil {
		return State{}, fmt.Errorf("read %q: %w", mcpPath, err)
	}
	return State{Created: raw == nil, Original: raw}, nil
}

func Record(originPath string, state State) error {
	if _, err := os.Stat(originPath); err == nil {
		return nil
	}
	body, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("marshal mcp origin: %w", err)
	}
	return disk.WriteFileAtomic(originPath, body, disk.ModeFilePrivate)
}

func Read(originPath string) (recorded State, found bool) {
	raw, err := disk.ReadOptional(originPath)
	if err != nil || raw == nil {
		return State{}, false
	}
	if err = json.Unmarshal(raw, &recorded); err != nil {
		return State{}, false
	}
	return recorded, true
}

func Settle(doc *jsondoc.Document, mcpPath, originPath string) error {
	recorded, found := Read(originPath)
	restore := found && !recorded.Created &&
		(doc.Len() == 0 || doc.Matches(recorded.Original))
	switch {
	case restore:
		if err := disk.WriteFileAtomic(
			mcpPath,
			recorded.Original,
			disk.ModeFilePrivate,
		); err != nil {
			return fmt.Errorf("restore %q: %w", mcpPath, err)
		}
	case found && recorded.Created && doc.Len() == 0:
		if err := os.Remove(mcpPath); err != nil {
			return fmt.Errorf("remove %q: %w", mcpPath, err)
		}
	default:
		if err := doc.Save(); err != nil {
			return fmt.Errorf("save %q: %w", mcpPath, err)
		}
	}
	if err := os.Remove(originPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove mcp origin: %w", err)
	}
	return nil
}
