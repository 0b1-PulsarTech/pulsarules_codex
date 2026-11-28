---
id: sealed-step-pipeline
name: Sealed step pipeline
description: A fixed multi-step flow is a pipeline of sealed steps - each has a StepID, the interface is sealed by a private method, a builder fixes the order in code and filters by options, and the runner returns executed ids so a resumed run skips them.
tags:
    - go
    - architecture
dependencies:
    - types
---

# Sealed step pipeline

> A flow with a fixed order of steps (import, provisioning, onboarding) is a pipeline: one type per
> step, a sealed interface so no outside package can add one, a builder that fixes the order in code,
> and a runner that reports which steps ran so a resumed run can skip them.

Applies to: a multi-step flow whose order is decided by the code, not by data.

{{define "when"}}
- A flow of three or more ordered steps that may fail midway and be resumed.
- Steps are optional per run and filtered by options.
{{end}}

{{define "recipe"}}
```go
type Step interface {
    StepID() string
    Run(ctx context.Context, state *State) error
    sealed()
}

type baseStep struct{ id string }

func (base baseStep) StepID() string { return base.id }
func (baseStep) sealed()             {}

type createAccount struct{ baseStep }

func newCreateAccount() Step { return createAccount{baseStep{id: "create_account"}} }

func Build(opts Options) []Step {
    steps := []Step{newCreateAccount(), newSeedData(), newNotify()}
    return slices.DeleteFunc(steps, func(step Step) bool { return opts.Skips(step.StepID()) })
}

func Run(ctx context.Context, steps []Step, state *State, done map[string]bool) ([]string, error) {
    var executed []string
    for _, step := range steps {
        if done[step.StepID()] {
            continue
        }
        if err := step.Run(ctx, state); err != nil {
            return executed, fmt.Errorf("step %s: %w", step.StepID(), err)
        }
        executed = append(executed, step.StepID())
    }
    return executed, nil
}
```

One step per file, named `step_<name>.go`, with its own `_test.go`.

Bad, an inline chain with no record of what ran, no skip and no resume:

```go
func Run(ctx context.Context, state *State) error {
    if err := createAccount(ctx, state); err != nil {
        return err
    }
    if err := seedData(ctx, state); err != nil {
        return err
    }
    return notify(ctx, state)
}
```

Good, ordered steps run through the runner, which reports what ran and skips what is done:

```go
executed, err := Run(ctx, Build(opts), state, done)
```
{{end}}

{{define "forbidden"}}
- An open step interface that other packages implement, or an order assembled from configuration data.
- A runner that swallows a step error or returns no record of what ran.
- Several steps in one file, or a step that reaches into another step's private state.
{{end}}

{{define "validation"}}
- [ ] The step interface has a private method supplied by an embedded base struct.
- [ ] The builder fixes the order in code and filters through options.
- [ ] The runner returns the executed step ids and a resumed run skips them.
- [ ] One step per `step_<name>.go`, each with a test.
{{end}}
