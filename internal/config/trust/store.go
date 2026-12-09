package trust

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

const (
	FileName = "trusted-commands.json"

	storeVersion   = 1
	maxGrantsPerID = 32
)

var (
	ErrNoConfigDir = errors.New("no user config directory to keep the trust record in")
	ErrBadStore    = errors.New("trust record is unreadable")
)

type Records map[Identity][]Digest

func (records Records) Holds(identity Identity, digest Digest) bool {
	return slices.Contains(records[identity], digest)
}

type storeFile struct {
	Version int     `json:"version"`
	Repos   Records `json:"repos"`
}

type Store struct {
	dir string
}

func NewStore(dir string) Store {
	return Store{dir: dir}
}

func (store Store) Path() string {
	if store.dir == "" {
		return ""
	}
	return filepath.Join(store.dir, FileName)
}

func (store Store) Load() (Records, error) {
	const maxStoreBytes = 1 << 20
	if store.dir == "" {
		return Records{}, nil
	}
	content, err := disk.ReadBounded(store.Path(), maxStoreBytes)
	if errors.Is(err, fs.ErrNotExist) {
		return Records{}, nil
	}
	if err != nil {
		return Records{}, fmt.Errorf("read trust record: %w", err)
	}
	var stored storeFile
	if len(content) > maxStoreBytes || json.Unmarshal(content, &stored) != nil ||
		stored.Version != storeVersion {
		return Records{}, ErrBadStore
	}
	if stored.Repos == nil {
		stored.Repos = Records{}
	}
	return stored.Repos, nil
}

func (store Store) Grant(identity Identity, digest Digest) error {
	if store.dir == "" {
		return ErrNoConfigDir
	}
	records, err := store.Load()
	if err != nil && !errors.Is(err, ErrBadStore) {
		return err
	}
	if errors.Is(err, ErrBadStore) {
		// The unreadable record may hold grants worth recovering by hand, so it is kept aside.
		if err = os.Rename(store.Path(), store.Path()+".bak"); err != nil {
			return fmt.Errorf("keep bad trust record: %w", err)
		}
	}
	if records.Holds(identity, digest) {
		return nil
	}
	granted := append(records[identity], digest)
	// The newest grants win, so a repo switching branches cannot grow the file without bound.
	records[identity] = granted[max(0, len(granted)-maxGrantsPerID):]
	encoded, err := json.MarshalIndent(storeFile{Version: storeVersion, Repos: records}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode trust record: %w", err)
	}
	if err = os.MkdirAll(store.dir, 0o700); err != nil {
		return fmt.Errorf("make trust dir: %w", err)
	}
	if err = disk.WriteFileAtomic(store.Path(), append(encoded, '\n'), 0o600); err != nil {
		return fmt.Errorf("write trust record: %w", err)
	}
	return nil
}
