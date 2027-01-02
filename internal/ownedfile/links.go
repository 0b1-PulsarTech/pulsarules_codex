package ownedfile

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

func followLinks(path string) string {
	resolved, err := filepath.EvalSymlinks(path)
	if err == nil {
		return resolved
	}
	if !errors.Is(err, fs.ErrNotExist) {
		// A parent that is no directory fails the later mkdir with the caller's usual wording.
		return path
	}
	target, err := os.Readlink(path)
	if err != nil {
		return path
	}
	// Joined without cleaning: ".." counts from where the link really is, not from the path typed.
	dir, name := filepath.Split(target)
	if !filepath.IsAbs(target) {
		dir = filepath.Dir(path) + string(filepath.Separator) + dir
	}
	if dir, err = filepath.EvalSymlinks(dir); err != nil {
		return path
	}
	return followLinks(filepath.Join(dir, name))
}
