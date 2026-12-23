package summarycache

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"time"
)

type entry struct {
	path string
	size int64
	used time.Time
}

func (store *Store) Prune() {
	if store == nil || !store.isDirty.Swap(false) {
		return
	}
	if err := store.prune(); err != nil {
		store.logger.Debug("summary cache not pruned", slog.Any("error", err))
	}
}

func (store *Store) prune() error {
	const keepNum, keepDen = 3, 4
	entries, total, err := store.entries()
	if err != nil {
		return err
	}
	if total <= int64(store.limit) {
		return nil
	}
	slices.SortFunc(entries, func(left, right entry) int { return left.used.Compare(right.used) })
	// Below the ceiling, so a cache at its limit is not pruned again on every run.
	target := int64(store.limit) / keepDen * keepNum
	var failures []error
	for _, item := range entries {
		if total <= target {
			break
		}
		if err = os.Remove(item.path); err != nil && !errors.Is(err, fs.ErrNotExist) {
			failures = append(failures, err)
			continue
		}
		total -= item.size
	}
	if len(failures) > 0 {
		return fmt.Errorf("remove old summaries: %w", errors.Join(failures...))
	}
	return nil
}

func (store *Store) entries() (found []entry, total int64, err error) {
	err = filepath.WalkDir(store.dir, func(path string, item fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return skipGone(walkErr)
		}
		if item.IsDir() {
			return nil
		}
		stat, statErr := item.Info()
		if statErr != nil {
			return skipGone(statErr)
		}
		found = append(found, entry{path: path, size: stat.Size(), used: stat.ModTime()})
		total += stat.Size()
		return nil
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list summary cache: %w", err)
	}
	return found, total, nil
}

func skipGone(err error) error {
	// Another process prunes the same directory.
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
