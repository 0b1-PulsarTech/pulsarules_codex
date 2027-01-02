package agentslink

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func Apply(links []Link) (applied int, err error) {
	var failures []error
	for _, link := range links {
		switch link.State {
		case StateLink:
		case StateRelink:
			var isDropped bool
			if isDropped, err = dropLink(link.Path); err != nil {
				failures = append(failures, fmt.Errorf("remove the broken link: %w", err))
			}
			if !isDropped {
				continue
			}
		default:
			continue
		}
		err = os.Symlink(link.Target, link.Path)
		if errors.Is(err, fs.ErrExist) && leadsThere(link) {
			continue
		}
		if err != nil {
			failures = append(failures, fmt.Errorf("link the file: %w", err))
			continue
		}
		applied++
	}
	return applied, errors.Join(failures...)
}

func isBroken(path string) bool {
	there, err := os.Lstat(path)
	if err != nil || there.Mode()&fs.ModeSymlink == 0 {
		return false
	}
	_, err = os.Stat(path)
	return errors.Is(err, fs.ErrNotExist)
}

func leadsThere(link Link) bool {
	reached, reachedErr := os.Stat(link.Path)
	wanted, wantedErr := os.Stat(link.Target)
	return reachedErr == nil && wantedErr == nil && os.SameFile(reached, wanted)
}

func dropLink(path string) (isDropped bool, err error) {
	if !isBroken(path) {
		return false, nil
	}
	// The link is moved aside before it is judged, so what is removed is what was judged.
	var hold *os.File
	hold, err = os.CreateTemp(filepath.Dir(path), ".pulsarules-aside-*")
	if err != nil {
		return false, fmt.Errorf("reserve a name: %w", err)
	}
	if err = errors.Join(hold.Close(), os.Rename(path, hold.Name())); err != nil {
		return false, errors.Join(err, os.Remove(hold.Name()))
	}
	if isBroken(hold.Name()) {
		return true, removeAside(hold.Name())
	}
	return false, giveBack(hold.Name(), path)
}

func giveBack(aside, path string) error {
	// A hard link never replaces a file, so one written meanwhile is not lost either.
	if err := os.Link(aside, path); err != nil {
		return fmt.Errorf("your file is kept as %s: %w", aside, err)
	}
	return removeAside(aside)
}

func removeAside(aside string) error {
	if err := os.Remove(aside); err != nil {
		return fmt.Errorf("remove what was moved aside: %w", err)
	}
	return nil
}
