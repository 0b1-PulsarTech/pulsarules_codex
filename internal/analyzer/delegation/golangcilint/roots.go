package golangcilint

import (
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
