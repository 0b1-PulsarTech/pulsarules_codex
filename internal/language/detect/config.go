package detect

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

// ConfigFileName is the legacy language cache: read once to migrate, then removed, never written.
const ConfigFileName = ".pulsarules-languages.json"

type configFile struct {
	Languages []string `json:"languages"`
}

func configPath(repoDir string) string {
	return filepath.Join(repoDir, ConfigFileName)
}

func LoadConfig(repoDir string) (set Set, ok bool, err error) {
	var raw []byte
	raw, err = disk.ReadOptional(configPath(repoDir))
	if err != nil {
		return Set{}, false, err
	}
	// No legacy file means there is nothing to migrate.
	if raw == nil {
		return Set{}, false, nil
	}
	var cfg configFile
	if err = json.Unmarshal(raw, &cfg); err != nil {
		return Set{}, false, fmt.Errorf("parse %q: %w", configPath(repoDir), err)
	}
	langs := make([]Language, len(cfg.Languages))
	for idx, name := range cfg.Languages {
		langs[idx] = Language(name)
	}
	return NewSet(langs...), true, nil
}

func RemoveConfig(repoDir string) (removed bool, err error) {
	if err = os.Remove(configPath(repoDir)); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("remove %q: %w", configPath(repoDir), err)
	}
	return true, nil
}
