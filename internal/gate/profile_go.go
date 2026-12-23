package gate

import (
	"os"
	"slices"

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
