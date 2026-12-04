package claudelocal

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

const RecordFileName = ".pulsarules_mcp_local.json"

type recorded struct {
	Entry       Entry    `json:"entry"`
	Bases       []string `json:"bases"`
	Preexisting bool     `json:"preexisting,omitempty"`
}

type record map[string]recorded

func RecordPath(base string) string {
	return filepath.Join(ProjectKey(base), ".claude", RecordFileName)
}

func readRecord(base string) (record, error) {
	raw, err := disk.ReadOptional(RecordPath(base))
	if err != nil {
		return record{}, fmt.Errorf("read mcp local record: %w", err)
	}
	if raw == nil {
		return record{}, nil
	}
	var owned record
	if err = json.Unmarshal(raw, &owned); err != nil || owned == nil {
		return record{}, fmt.Errorf("%q is unreadable", RecordPath(base))
	}
	return owned, nil
}

func (owned record) save(base string) error {
	path := RecordPath(base)
	if len(owned) == 0 {
		if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %q: %w", path, err)
		}
		// Only an empty directory goes, so a .claude of the user's is never touched.
		_ = os.Remove(filepath.Dir(path))
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), disk.ModeDirPrivate); err != nil {
		return fmt.Errorf("create %q: %w", filepath.Dir(path), err)
	}
	body, err := json.Marshal(owned)
	if err != nil {
		return fmt.Errorf("marshal mcp local record: %w", err)
	}
	return disk.WriteFileAtomic(path, body, disk.ModeFilePrivate)
}

func (owned record) owns(name string, have Entry) bool {
	written, found := owned[name]
	return found && !written.Preexisting && have.Same(written.Entry)
}

func heldLocally(name string, local map[string]Entry, owned record) bool {
	have, present := local[name]
	return present && !owned.owns(name, have)
}

func (owned record) own(name string, entry Entry, base string) {
	bases := owned[name].Bases
	if !slices.Contains(bases, base) {
		bases = append(slices.Clone(bases), base)
	}
	owned[name] = recorded{Entry: entry, Bases: bases, Preexisting: owned[name].Preexisting}
}

func (owned record) observe(name string, entry Entry, base string) {
	if _, found := owned[name]; found {
		owned.own(name, entry, base)
		return
	}
	owned.adopt(name, entry, base)
}

func (owned record) adopt(name string, entry Entry, base string) {
	owned[name] = recorded{Entry: entry, Bases: []string{base}, Preexisting: true}
}

func (owned record) uses(name, base string) bool {
	return slices.Contains(owned[name].Bases, base)
}

func (owned record) release(name, base string) {
	entry := owned[name]
	entry.Bases = slices.DeleteFunc(slices.Clone(entry.Bases), func(other string) bool {
		return other == base
	})
	owned[name] = entry
}

func (owned record) isSoleUser(name, base string) bool {
	return len(owned[name].Bases) == 1 && owned.uses(name, base)
}
