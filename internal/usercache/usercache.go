package usercache

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

var ErrRelativeDir = errors.New("cache home is not an absolute path")

func Dir() (string, error) {
	// The standard library reads this variable on some Unix systems only, never on darwin.
	base := os.Getenv("XDG_CACHE_HOME")
	if base != "" && !filepath.IsAbs(base) {
		return "", ErrRelativeDir
	}
	if base != "" {
		return base, nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("find the platform cache directory: %w", err)
	}
	return dir, nil
}
