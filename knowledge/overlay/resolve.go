package overlay

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func Resolve(spec, configDir, projectRoot string) (string, error) {
	if spec == "" {
		return "", errors.New("empty overlay name")
	}
	if filepath.IsAbs(spec) {
		return resolveOverlayDir(spec, projectRoot)
	}
	if spec == "." || spec == ".." || strings.ContainsAny(spec, `/\`) {
		return "", fmt.Errorf("overlay %q is neither a name nor an absolute directory", spec)
	}
	if configDir == "" {
		return "", fmt.Errorf("overlay %q: no user config directory to search", spec)
	}
	dir := filepath.Join(configDir, "pulsarules", "overlays", spec)
	if _, err := os.Stat(dir); err != nil {
		return "", fmt.Errorf("overlay %q not found at %s: %w", spec, dir, err)
	}
	return resolveOverlayDir(dir, projectRoot)
}

func resolveOverlayDir(dir, projectRoot string) (string, error) {
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return "", fmt.Errorf("overlay directory %s: %w", dir, err)
	}
	if projectRoot == "" {
		// A global install has no project to keep the overlay out of.
		return resolved, nil
	}
	root, err := filepath.EvalSymlinks(projectRoot)
	if err != nil {
		return "", fmt.Errorf("project root %s: %w", projectRoot, err)
	}
	rel, err := filepath.Rel(root, resolved)
	if err != nil {
		return "", fmt.Errorf("overlay directory %s: %w", dir, err)
	}
	if rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return "", fmt.Errorf("overlay directory %s is inside the project %s", dir, projectRoot)
	}
	return resolved, nil
}
