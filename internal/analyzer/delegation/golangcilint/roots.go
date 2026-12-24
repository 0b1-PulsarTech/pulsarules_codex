package golangcilint

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type lintRoots struct {
	project string
	bases   []string
	changed []string
}

func newLintRoots(target lintTarget, configFlag string) lintRoots {
	bases := []string{target.project, target.module}
	if target.isIsolated {
		// The call runs in the module, so with no config the report is relative to it.
		slices.Reverse(bases)
	}
	if configFlag != "" {
		// The default relative-path-mode reports against the config dir.
		bases = slices.Insert(bases, 0, filepath.Dir(configFlag))
	}
	return lintRoots{project: target.project, bases: bases, changed: target.changed}
}

func (roots lintRoots) place(name string) (string, bool) {
	var places []string
	for _, base := range append(slices.Clip(roots.bases), roots.project) {
		if rel, inside := roots.within(base, name); inside {
			places = append(places, rel)
		}
	}
	if len(places) == 0 {
		return name, false
	}
	existing := slices.DeleteFunc(slices.Clone(places), func(rel string) bool {
		_, err := os.Stat(filepath.Join(roots.project, rel))
		return err != nil
	})
	// The report does not say which relative-path-mode the config chose, so the disk decides.
	for _, rel := range existing {
		if slices.Contains(roots.changed, path.Dir(rel)) {
			return rel, true
		}
	}
	return append(existing, places...)[0], true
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

func (issue lintIssue) atBuildError() lintIssue {
	header, rest, _ := strings.Cut(strings.TrimPrefix(issue.Text, ": "), "\n")
	if !issue.isBuildError() || !strings.HasPrefix(header, "# ") {
		return issue
	}
	// Both linters put a package error on line 1 of its first file; the text holds the real place.
	for text := range strings.SplitSeq(rest, "\n") {
		file, place, _ := strings.Cut(text, ".go:")
		digits, _, _ := strings.Cut(place, ":")
		if line, err := strconv.Atoi(digits); err == nil && line > 0 {
			issue.Pos = lintPos{Filename: strings.TrimPrefix(file, "vet: ") + ".go", Line: line}
			return issue
		}
	}
	return issue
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
			file := filepath.Join(candidate, name)
			if _, err := os.Stat(file); err == nil {
				return file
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
