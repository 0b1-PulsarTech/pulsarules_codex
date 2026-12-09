package loader

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
)

func readBounded(path string) ([]byte, error) {
	// One byte past the cap is enough for Parse to reject the file without reading all of it.
	content, err := disk.ReadBounded(path, strictyaml.MaxFileBytes)
	if err != nil {
		return nil, readFault(err)
	}
	return content, nil
}

func readFault(err error) error {
	// The display name already shows the file, and an absolute path could fill the line.
	if pathErr, isPath := errors.AsType[*fs.PathError](err); isPath {
		return fmt.Errorf("read config: %s: %w", pathErr.Op, pathErr.Err)
	}
	return fmt.Errorf("read config: %w", err)
}

func loadExplicit(root, explicit string, rules projectfile.Rules) (*projectfile.File, error) {
	file, err := loadFile(explicit, explicit, rules)
	if err != nil {
		return nil, err
	}
	if !inWorkTree(root, explicit) {
		file.MarkTrust(pass.TrustImplicit)
		return file, nil
	}
	// A file inside the work tree can be committed, so it is held to the tracked-file rules.
	if err = trackedFault(file); err != nil {
		return nil, err
	}
	return file, nil
}

func inWorkTree(root, path string) bool {
	if root == "" {
		return false
	}
	absRoot, rootAbsErr := filepath.Abs(root)
	absPath, absErr := filepath.Abs(path)
	if rootAbsErr != nil || absErr != nil {
		return false
	}
	realRoot, rootErr := filepath.EvalSymlinks(absRoot)
	realPath, pathErr := filepath.EvalSymlinks(absPath)
	if rootErr != nil || pathErr != nil {
		return false
	}
	rel, err := filepath.Rel(realRoot, realPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	// The git dir holds the private file, which is never published.
	return rel != ".git" && !strings.HasPrefix(rel, ".git"+string(filepath.Separator))
}
