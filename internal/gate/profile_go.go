package gate

import (
	"os"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type GoLint struct {
	CoveredBy string
	Covered   []string
	Fault     string
	Run       []string
	// Uncovered is what left governance out, so it no longer covers the lint.
	Uncovered Origin
}

func goProfile() profile {
	const lintNoGoFiles = 5
	return profile{lang: language.Go, steps: []profileStep{
		// -o keeps a lone main package from writing a binary into the repo.
		{kind: KindBuild, run: []string{"go", "build", "-o", os.DevNull, argsSlot, "./..."}},
		{
			kind: KindTest, decoder: "go-test-json",
			run: []string{"go", "test", "-p", "{parallel}", "-json", argsSlot, "./..."},
			// A cached pass proves nothing about the tree that gets tagged.
			releaseArgs: []string{"-race", "-count=1"},
		},
		// Both linters exit 5 for a module with no go files.
		{kind: KindLint, skip: []int{lintNoGoFiles}},
	}}
}

func standForGo(plan Plan, kind Kind) {
	steps := goProfile().steps
	at := slices.IndexFunc(steps, func(spec profileStep) bool { return spec.kind == kind })
	for idx, step := range plan {
		base, _, _ := strings.Cut(step.ID, "@")
		// A step named for another stack's profile step stands for that stack alone.
		if isProfileID(base) && base != string(kind) && base != "go-"+string(kind) {
			continue
		}
		plan[idx].releaseArgs, plan[idx].isReplaced = steps[at].releaseArgs, true
	}
}

func (input Input) goLintStep(step Step) Step {
	if input.GoLint.Uncovered != (Origin{}) {
		step.Origin = append(step.Origin, input.GoLint.Uncovered)
	}
	isCovered := len(input.uncoveredLintDirs(input.Roots[language.Go])) == 0
	switch {
	case isCovered:
		step.Status, step.Reason = StatusSkipped, "covered by "+input.GoLint.CoveredBy
		return step
	case input.GoLint.Fault != "":
		step.Status, step.Reason = StatusUnavailable, input.GoLint.Fault
		return step
	}
	step.Run = slices.Clone(input.GoLint.Run)
	return input.checked(step)
}

func (input Input) stepDirs(lang language.ID, kind Kind, dirs []string) []string {
	if lang != language.Go {
		return dirs
	}
	if kind == KindLint {
		if rest := input.uncoveredLintDirs(dirs); len(rest) > 0 {
			return rest
		}
		return []string{"."}
	}
	if len(input.GoWork) == 0 {
		return dirs
	}
	outside := slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool {
		return slices.Contains(input.GoWork, dir)
	})
	return append([]string{"."}, outside...)
}

func (input Input) uncoveredLintDirs(dirs []string) []string {
	if input.GoLint.CoveredBy == "" {
		return dirs
	}
	return slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool {
		return slices.Contains(input.GoLint.Covered, dir)
	})
}

func workspaceRun(run, uses []string) []string {
	// "./..." does not reach across a workspace, so every used module is named.
	targets := make([]string, 0, len(uses))
	for _, use := range uses {
		switch {
		case use == ".":
			targets = append(targets, "./...")
		case path.IsAbs(use) || strings.HasPrefix(use, "../"):
			targets = append(targets, use+"/...")
		default:
			targets = append(targets, "./"+use+"/...")
		}
	}
	kept := slices.DeleteFunc(run, func(arg string) bool { return arg == "./..." })
	return append(kept, targets...)
}
