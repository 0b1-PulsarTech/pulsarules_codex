package docs

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

func removeOwnedNested(dir string) error {
	var files, subdirs []string
	walkErr := filepath.WalkDir(dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || path == dir {
			return err
		}
		if entry.IsDir() {
			subdirs = append(subdirs, path)
		}
		if entry.Type().IsRegular() && filepath.Dir(path) != dir {
			files = append(files, path)
		}
		return nil
	})
	if walkErr != nil {
		return fmt.Errorf("walk %q: %w", dir, walkErr)
	}
	for _, file := range files {
		outcome, _, err := ownedfile.RemoveOwned(file)
		if err != nil {
			return err
		}
		if outcome != ownedfile.Removed {
			continue
		}
		base := filepath.Base(file)
		if _, err = gitignore.Remove(filepath.Dir(file), base, gitignoreName); err != nil {
			return fmt.Errorf("remove gitignore entries in %q: %w", filepath.Dir(file), err)
		}
	}
	slices.Reverse(subdirs)
	for _, sub := range subdirs {
		if err := disk.RemoveEmptyDir(sub); err != nil {
			return fmt.Errorf("remove empty dir: %w", err)
		}
	}
	return nil
}
