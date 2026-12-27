package mcp

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/version"
	"os"
	"path/filepath"

	"golang.org/x/mod/modfile"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/usercache"
)

func goWorkDir(repoDir string) (string, error) {
	const digestChars = 16
	cache, err := usercache.Dir()
	if err != nil {
		return "", fmt.Errorf("locate the user cache directory: %w", err)
	}
	key := repoDir
	if resolved, evalErr := filepath.EvalSymlinks(repoDir); evalErr == nil {
		key = resolved
	}
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(
		cache,
		"pulsarules",
		"gowork",
		hex.EncodeToString(sum[:])[:digestChars],
	), nil
}

func moduleDirs(repoDir string, modules []string) (dirs []string, goVersion string) {
	// The go command reads a go.mod with no go line as go 1.16.
	const implicitGoVersion = "1.16"
	for _, rel := range modules {
		dir := filepath.Join(repoDir, rel)
		//nolint:gosec // G304: a module of the project being installed.
		raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			continue
		}
		parsed, err := modfile.ParseLax("go.mod", raw, nil)
		if err != nil {
			continue
		}
		modVersion := implicitGoVersion
		if parsed.Go != nil {
			modVersion = parsed.Go.Version
		}
		dirs = append(dirs, dir)
		if version.Compare("go"+modVersion, "go"+goVersion) > 0 {
			goVersion = modVersion
		}
	}
	return dirs, goVersion
}

func renderGoWork(dirs []string, goVersion string) ([]byte, error) {
	work, err := modfile.ParseWork("go.work", nil, nil)
	if err != nil {
		return nil, fmt.Errorf("start go.work: %w", err)
	}
	if err = work.AddGoStmt(goVersion); err != nil {
		return nil, fmt.Errorf("add go statement %q: %w", goVersion, err)
	}
	for _, dir := range dirs {
		if err = work.AddUse(dir, ""); err != nil {
			return nil, fmt.Errorf("add use %q: %w", dir, err)
		}
	}
	return modfile.Format(work.Syntax), nil
}

func GoWork(repoDir string, modules []string) (string, error) {
	_, statErr := os.Stat(filepath.Join(repoDir, "go.work"))
	dirs, goVersion := moduleDirs(repoDir, modules)
	if statErr == nil || len(dirs) < 2 {
		return "", RemoveGoWork(repoDir)
	}
	text, err := renderGoWork(dirs, goVersion)
	if err != nil {
		return "", err
	}
	dir, err := goWorkDir(repoDir)
	if err != nil {
		return "", err
	}
	if err = os.MkdirAll(dir, 0o700); err != nil {
		return "", fmt.Errorf("create %q: %w", dir, err)
	}
	path := filepath.Join(dir, "go.work")
	if err = os.WriteFile(path, text, 0o600); err != nil {
		return "", fmt.Errorf("write %q: %w", path, err)
	}
	return path, nil
}

func ReleaseGoWork(repoDir string, configs ...string) error {
	dir, err := goWorkDir(repoDir)
	if err != nil {
		return err
	}
	named := []byte(filepath.Join(dir, "go.work"))
	for _, config := range configs {
		raw, readErr := os.ReadFile(config) //nolint:gosec // a host config of this project.
		if readErr == nil && bytes.Contains(raw, named) {
			return nil
		}
	}
	return RemoveGoWork(repoDir)
}

func RemoveGoWork(repoDir string) error {
	dir, err := goWorkDir(repoDir)
	if err != nil {
		return err
	}
	if err = os.RemoveAll(dir); err != nil {
		return fmt.Errorf("remove %q: %w", dir, err)
	}
	return nil
}
