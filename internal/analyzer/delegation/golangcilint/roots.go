package golangcilint

import (
	"os"
	"path/filepath"
	"strings"
)

type lintRoots struct {
	project string
	anchor  string
}

func newLintRoots(projectDir, configFlag string) lintRoots {
	anchor := projectDir
	if configFlag != "" {
		anchor = filepath.Dir(configFlag)
	}
	return lintRoots{project: projectDir, anchor: anchor}
}

func (roots lintRoots) place(name string) (string, bool) {
	// The default relative-path-mode reports against the config dir; the run dir is the fallback.
	for _, base := range []string{roots.anchor, roots.project} {
		if rel, inside := roots.within(base, name); inside {
			return rel, true
		}
	}
	return name, false
}

func (roots lintRoots) within(base, name string) (string, bool) {
	abs := name
	if !filepath.IsAbs(name) {
		abs = filepath.Join(base, name)
	}
	rel, err := filepath.Rel(roots.project, abs)
	if err != nil {
		return "", false
	}
	rel = filepath.ToSlash(rel)
	if rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	return rel, true
}

func ConfigPath(projectDir, configPath string) string {
	if configPath != "" {
		// Absolute, because each runner resolves it from its own working dir.
		if filepath.IsAbs(configPath) {
			return configPath
		}
		return filepath.Join(projectDir, configPath)
	}
	for _, candidate := range []string{
		projectDir,
		filepath.Join(projectDir, "tools"),
		filepath.Join(projectDir, "build"),
	} {
		// The names golangci-lint itself looks for, in its order.
		for _, name := range []string{".golangci.yml", ".golangci.yaml", ".golangci.toml", ".golangci.json"} {
			path := filepath.Join(candidate, name)
			if _, err := os.Stat(path); err == nil {
				return path
			}
		}
	}
	return ""
}

func extractJSON(out []byte) []byte {
	start := -1
	for pos, char := range out {
		if char == '{' {
			start = pos
			break
		}
	}
	if start < 0 {
		return out
	}
	end := -1
	for pos := len(out) - 1; pos >= start; pos-- {
		if out[pos] == '}' {
			end = pos
			break
		}
	}
	if end < 0 {
		return out
	}
	return out[start : end+1]
}
