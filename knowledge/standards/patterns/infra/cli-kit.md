---
id: cli-kit
name: CLI kit
description: One shared kit owns command registration, the --apply/--dry-run flags, dispatch by a name map and count printing, so no command re-implements them.
tags:
    - go
    - cli
dependencies:
    - cli-commands
---

# CLI kit

> A small shared package defines `Command`, `Group` and `Main`; it registers `--apply` and
> `--dry-run` for every command, dispatches by a name map (no switch) and prints counts. A command
> supplies only its plan-or-apply body.

Reference tools: the standard `flag` package.

{{define "when"}}
- Adding the first CLI command to a repo, or a new command group.
- A command is about to parse `--apply` or print counts itself.
{{end}}

{{define "recipe"}}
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
{{end}}

{{define "forbidden"}}
- A `switch` on the command name in `Main`; dispatch through the name map.
- A command registering its own `--apply` or `--dry-run`.
- A command printing counts with ad-hoc formatting.
{{end}}

{{define "validation"}}
- [ ] Commands are registered in a `Group` and reached through `Main`.
- [ ] No command declares `--apply` or `--dry-run` itself.
- [ ] Usage errors return 2 from the kit, not from the command.
{{end}}
