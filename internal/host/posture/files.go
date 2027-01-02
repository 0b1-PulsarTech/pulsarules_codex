package posture

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

type file struct {
	content        []byte
	mode           fs.FileMode
	exists, isLink bool
}

func inspect(path string) (found file, err error) {
	found.mode = disk.ModeFilePrivate
	if link, linkErr := os.Lstat(path); linkErr == nil {
		found.isLink = link.Mode()&fs.ModeSymlink != 0
	}
	var stat fs.FileInfo
	stat, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return found, nil
	}
	if err != nil {
		return found, fmt.Errorf("check %q: %w", path, err)
	}
	// Anything but a regular file may never end, as a pipe does.
	if !stat.Mode().IsRegular() {
		return found, fmt.Errorf("%q is not a regular file", path)
	}
	found.mode, found.exists = stat.Mode().Perm(), true
	// The path is one of the global files of an agent.
	found.content, err = os.ReadFile(path) //nolint:gosec // never from input
	if err != nil {
		return found, fmt.Errorf("read %q: %w", path, err)
	}
	return found, nil
}

func (found file) isLocked() bool { return found.exists && found.mode&0o200 == 0 }

func writeThrough(path string, body []byte, mode fs.FileMode) error {
	if err := disk.MakePrivateDir(filepath.Dir(path)); err != nil {
		return err
	}
	return disk.WriteFileAtomic(ownedfile.FollowLinks(path), body, mode)
}

func blocked(host, path, detail string) Step {
	return Step{Host: host, Path: path, Action: ActionBlocked, Detail: detail}
}
