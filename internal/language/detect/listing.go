package detect

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type Lister interface {
	ListFiles() ([]string, error) // slash-separated paths relative to the root
}

func listFiles(root string, opts Options) (files []string, reach int, err error) {
	var listErr error
	if opts.Lister != nil {
		if files, listErr = opts.Lister.ListFiles(); listErr == nil {
			return withoutSkipped(files, opts.ListSkips), 0, nil
		}
	}
	// A walk has no complete listing to lean on, so sources are sought only a few levels below a marker.
	const sourceReach = 4
	files, err = walkFiles(root, opts.MaxDepth+sourceReach, opts.WalkSkips)
	if err != nil && listErr != nil {
		err = errors.Join(listErr, err)
	}
	return files, sourceReach, err
}

func withoutSkipped(files []string, skips source.SkipSet) []string {
	kept := make([]string, 0, len(files))
	for _, raw := range files {
		file := strings.TrimPrefix(path.Clean(raw), "./")
		if !skips.SkipsPath(file) {
			kept = append(kept, file)
		}
	}
	return kept
}

func walkFiles(root string, deepest int, skips source.SkipSet) ([]string, error) {
	var files []string
	err := fs.WalkDir(
		os.DirFS(root),
		".",
		func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				// An unreadable root is no answer; one unreadable subdir must not blind detection.
				if path == "." {
					return walkErr
				}
				return nil //nolint:nilerr // skip the bad entry, keep walking.
			}
			if !entry.IsDir() {
				files = append(files, path)
				return nil
			}
			if path != "." && (skips.SkipsDir(entry.Name()) || dirDepth(path) > deepest) {
				return fs.SkipDir
			}
			return nil
		},
	)
	if err != nil {
		return nil, fmt.Errorf("walk %q: %w", root, err)
	}
	return files, nil
}
