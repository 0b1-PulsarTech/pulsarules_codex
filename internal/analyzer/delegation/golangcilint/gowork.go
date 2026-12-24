package golangcilint

import (
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint/touched"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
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
	project      string
	module       string
	packages     []string
	changed      []string
	isIsolated   bool
	isDiscovered bool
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

func (target lintTarget) env() []string {
	if !target.isIsolated {
		return nil
	}
	// Go refuses to load a module the enclosing go.work does not list.
	return []string{"GOWORK=off"}
}

func (target lintTarget) keep(hits []finding.Finding) []finding.Finding {
	return slices.DeleteFunc(hits, func(hit finding.Finding) bool {
		if hit.IsBuildError || hit.File == "" ||
			slices.Contains(target.changed, path.Dir(hit.File)) {
			return false
		}
		// Only a file known to be elsewhere is dropped; one that cannot be placed stays.
		_, err := os.Stat(filepath.Join(target.project, hit.File))
		return err == nil
	})
}

func vxcBatches(packages []string) [][]string {
	const wholeModuleIsCheaper = 8
	var calls [][]string
	for _, dir := range packages {
		// vxc v0.5.1 lints a directory with everything below it, so an ancestor covers it.
		isCovered := slices.ContainsFunc(calls, func(batch []string) bool {
			return batch[0] == "." || strings.HasPrefix(dir, batch[0]+"/")
		})
		if !isCovered {
			// One call each: vxc loads the whole tree below the common parent of its arguments.
			calls = append(calls, []string{dir})
		}
	}
	if len(calls) == 0 || len(calls) > wholeModuleIsCheaper {
		return [][]string{nil}
	}
	return calls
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

func fullTargets(projectDir string, selected []string, sources source.Provider) []lintTarget {
	listed := moduleTargets(projectDir, selected)
	if sources == nil || len(selected) > 0 {
		return listed
	}
	hasWork, workspace := hasGoWork(projectDir), projectWorkspace(projectDir)
	var found []lintTarget
	for _, dir := range touched.ModuleDirs(sources) {
		if !hasWork || !workspace.Lists(dir) {
			found = append(found, lintTarget{
				project: projectDir, module: filepath.Join(projectDir, dir),
				isIsolated: workspace.Isolates(dir), isDiscovered: true,
			})
		}
	}
	// Without a go.work the modules found replace the single call at the root.
	if !hasWork && len(found) > 0 {
		return found
	}
	return append(listed, found...)
}

func LintedDirs(projectDir string, sources source.Provider) []string {
	targets := fullTargets(projectDir, nil, sources)
	dirs := make([]string, 0, len(targets))
	for _, target := range targets {
		if rel, err := filepath.Rel(projectDir, target.module); err == nil {
			dirs = append(dirs, filepath.ToSlash(rel))
		}
	}
	return dirs
}

func packageTargets(projectDir string, selection touched.Selection) []lintTarget {
	targets := make([]lintTarget, 0, len(selection.Modules))
	for _, module := range selection.Modules {
		targets = append(targets, lintTarget{
			project: projectDir, module: filepath.Join(projectDir, module.Dir),
			packages: module.Packages, changed: selection.Changed, isIsolated: module.IsIsolated,
		})
	}
	return targets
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
