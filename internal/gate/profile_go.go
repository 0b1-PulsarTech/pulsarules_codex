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
	Fault     string
	Run       []string
}

func goProfile() profile {
	return profile{lang: language.Go, steps: []profileStep{
		// -o keeps a lone main package from writing a binary into the repo.
		{kind: KindBuild, run: []string{"go", "build", "-o", os.DevNull, "./..."}},
		{
			kind: KindTest, decoder: "go-test-json",
			run: []string{"go", "test", "-p", "{parallel}", "-json", "./..."},
		},
		{kind: KindLint},
	}}
}

func (input Input) goLintStep(step Step) Step {
	switch {
	case input.GoLint.CoveredBy != "":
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
		if input.GoLint.CoveredBy != "" || input.GoLint.Fault != "" {
			return []string{"."}
		}
		return dirs
	}
	if len(input.GoWork) == 0 {
		return dirs
	}
	outside := slices.DeleteFunc(slices.Clone(dirs), func(dir string) bool {
		return slices.Contains(input.GoWork, dir)
	})
	return append([]string{"."}, outside...)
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
