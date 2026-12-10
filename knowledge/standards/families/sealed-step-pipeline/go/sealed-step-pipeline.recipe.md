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
