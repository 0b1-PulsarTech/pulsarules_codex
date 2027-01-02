package gitignore

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
)

func readMarked(dir string) (path string, lines []string, err error) {
	path = filepath.Join(dir, ".gitignore")
	var content []byte
	content, err = os.ReadFile(path) //nolint:gosec // path is under the caller's dir.
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return path, nil, nil
		}
		return path, nil, fmt.Errorf("read %q: %w", path, err)
	}
	// Only a file carrying the marker is ours to read or change.
	if !strings.Contains(string(content), ownedfile.Marker) {
		return path, nil, nil
	}
	return path, splitLines(string(content)), nil
}

func Entries(dir string) ([]string, error) {
	_, raw, err := readMarked(dir)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(trimLines(raw), func(line string) bool {
		return strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#")
	}), nil
}

func Prune(dir string, entries ...string) error {
	path, lines, err := readMarked(dir)
	if err != nil {
		return err
	}
	kept, removed := dropOwned(lines, entries)
	if len(removed) == 0 {
		return nil
	}
	if onlyMarker(kept) {
		if err = os.Remove(path); err != nil {
			return fmt.Errorf("remove %q: %w", path, err)
		}
		return nil
	}
	//nolint:gosec // path is under the caller's dir.
	if err = os.WriteFile(
		path,
		[]byte(strings.Join(kept, "\n")+"\n"),
		disk.ModeFilePrivate,
	); err != nil {
		return fmt.Errorf("write %q: %w", path, err)
	}
	return nil
}
