```go
type Mode int

const (
    ModePlan Mode = iota
    ModeApply
)

type Command struct {
    Name  string
    Usage string
    Flags func(*flag.FlagSet)
    Run   func(ctx context.Context, mode Mode, out io.Writer) error
}

type Group struct {
    Name     string
    Commands []Command
}

func Main(ctx context.Context, args []string, out io.Writer, groups ...Group) int {
    // build a name -> Command map from groups; unknown name or bad flags return 2
    // register --apply and --dry-run on each command's FlagSet; both set returns 2
    // run the command: error returns 1, success returns 0
}

func PrintCounts(out io.Writer, counts map[string]int) // key=value pairs, sorted, no free text
```

A command computes one plan and applies it only in `ModeApply`:

```go
func run(ctx context.Context, mode kit.Mode, out io.Writer) error {
    plan, err := computePlan(ctx)
    if err != nil {
        return fmt.Errorf("plan: %w", err)
    }
    if mode == kit.ModeApply {
        if err := plan.Apply(ctx); err != nil {
            return fmt.Errorf("apply: %w", err)
        }
    }
    kit.PrintCounts(out, plan.Counts(mode))
    return nil
}
```
