package golangcilint

import (
	"os"
	"path"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

func hasGoWork(projectDir string) bool {
	_, err := os.Stat(filepath.Join(projectDir, "go.work"))
	return err == nil
}

func parseGoWorkModules(projectDir string) []string {
	//nolint:gosec // G304: projectDir is the analyzed project root, not user input.
	src, err := os.ReadFile(filepath.Join(projectDir, "go.work"))
	if err != nil {
		return nil
	}
	modules, err := gomod.WorkUses(src)
	if err != nil {
		return nil
	}
	return modules
}

type lintTarget struct {
	project  string
	module   string
	packages []string
}

func (target lintTarget) packageDirs(from string) []string {
	dirs := make([]string, 0, len(target.packages))
	for _, dir := range target.packages {
		full := filepath.Join(target.project, dir)
		if rel, err := filepath.Rel(from, full); err == nil {
			full = "." + string(filepath.Separator) + rel
		}
		dirs = append(dirs, full)
	}
	return dirs
}

func (target lintTarget) keep(hits []finding.Finding) []finding.Finding {
	return slices.DeleteFunc(hits, func(hit finding.Finding) bool {
		return hit.File != "" && !filepath.IsAbs(hit.File) &&
			!slices.Contains(target.packages, path.Dir(hit.File))
	})
}

func moduleTargets(projectDir string, selected []string) []lintTarget {
	if !hasGoWork(projectDir) {
		return []lintTarget{{project: projectDir, module: projectDir}}
	}
	modules := selectedLintModules(parseGoWorkModules(projectDir), selected)
	if len(modules) == 0 && len(selected) == 0 {
		modules = []string{"."}
	}
	targets := make([]lintTarget, 0, len(modules))
	for _, module := range modules {
		targets = append(
			targets,
			lintTarget{project: projectDir, module: filepath.Join(projectDir, module)},
		)
	}
	return targets
}

func packageTargets(projectDir string, packages []string) []lintTarget {
	// The modules the full gate lints, so this run never reports what the gate would not.
	targets := moduleTargets(projectDir, nil)
	for _, dir := range packages {
		module := owningModule(projectDir, dir)
		for idx := range targets {
			if targets[idx].module == module {
				targets[idx].packages = append(targets[idx].packages, dir)
			}
		}
	}
	return slices.DeleteFunc(targets, func(target lintTarget) bool {
		return len(target.packages) == 0
	})
}

func owningModule(projectDir, dir string) string {
	for ; dir != "."; dir = path.Dir(dir) {
		candidate := filepath.Join(projectDir, dir)
		if _, err := os.Stat(filepath.Join(candidate, "go.mod")); err == nil {
			return candidate
		}
	}
	return filepath.Clean(projectDir)
}

func changedPackages(ctx *pass.Context) []string {
	var dirs []string
	for _, file := range ctx.ChangedFiles {
		dir := path.Dir(filepath.ToSlash(file.Path))
		if file.Extension != ".go" || ctx.Skips.SkipsPath(file.Path) || !gomod.IsPackageDir(dir) {
			continue
		}
		dirs = append(dirs, dir)
	}
	slices.Sort(dirs)
	return slices.DeleteFunc(slices.Compact(dirs), func(dir string) bool {
		// A deleted file still names its package, unless it was the last one there.
		left, err := filepath.Glob(filepath.Join(ctx.ProjectDir, dir, "*.go"))
		return err == nil && len(left) == 0
	})
}

func selectedLintModules(available, selected []string) []string {
	if len(selected) == 0 {
		return available
	}
	wanted := make(map[string]struct{}, len(selected))
	for _, module := range selected {
		wanted[filepath.Clean(module)] = struct{}{}
	}
	modules := make([]string, 0, len(selected))
	for _, module := range available {
		if _, ok := wanted[filepath.Clean(module)]; ok {
			modules = append(modules, module)
		}
	}
	return modules
}
