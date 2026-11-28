package pruneusermcp

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp/ide"
)

type Command struct {
	command.Apply
	env    flags.Environment
	claude ide.Claude
	keep   []string
}

func New(env flags.Environment, claude ide.Claude) *Command {
	return &Command{env: env, claude: claude}
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindApply(fs)
	fs.Var(
		flags.NewCommaList(&cmd.keep),
		"keep",
		"comma-separated server names to leave alone: `a,b`",
	)
}

func (cmd *Command) Run(out io.Writer) error {
	isApply, err := cmd.Enabled()
	if err != nil {
		return err
	}
	scope := flags.Scope{Home: cmd.env.Home, ConfigDir: cmd.env.ConfigDir}
	path, err := flags.UserClaudeJSON(scope)
	if err != nil {
		return fmt.Errorf("locate claude json: %w", err)
	}
	if path == "" {
		return errors.New("locate claude json: home directory is unknown")
	}
	plan, err := ide.Build(path, cmd.keep)
	if err != nil {
		return fmt.Errorf("plan: %w", err)
	}
	if len(plan.Candidates) == 0 {
		return say(out, "nothing to prune\n")
	}
	if err = say(out, "%s", plan.Format()); err != nil || !isApply {
		return err
	}
	return cmd.apply(out, plan)
}

func (cmd *Command) apply(out io.Writer, plan ide.Plan) error {
	result, err := plan.Apply(cmd.claude)
	if errors.Is(err, ide.ErrClaudeMissing) {
		if printErr := say(out, "run these by hand:\n%s", plan.Remedy()); printErr != nil {
			return printErr
		}
		return fmt.Errorf("apply: %w", err)
	}
	if err != nil && result.Backup == "" {
		return fmt.Errorf("apply: %w", err)
	}
	lines := reportLines(result)
	if err != nil {
		if printErr := say(out, "%s", lines); printErr != nil {
			return printErr
		}
		return fmt.Errorf("apply: %w", err)
	}
	return say(out, "%sapplied=%d\n", lines, len(result.Removed))
}

func say(out io.Writer, format string, args ...any) error {
	if _, err := fmt.Fprintf(out, format, args...); err != nil {
		return fmt.Errorf("print: %w", err)
	}
	return nil
}

func reportLines(result ide.Result) string {
	var report strings.Builder
	if result.Backup != "" {
		report.WriteString("backup: " + result.Backup + "\n")
	}
	for _, name := range result.Skipped {
		report.WriteString(ide.SkipNote(name) + "\n")
	}
	for _, name := range result.Removed {
		report.WriteString("removed " + name + "\n")
	}
	for _, name := range result.Failed {
		report.WriteString("failed " + name + "\n")
	}
	return report.String()
}
