package gate

import (
	"context"
	"flag"
	"fmt"
	"io"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
)

type Command struct {
	command.Project
	judgement
	rng     string
	format  string
	isPrint bool
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` to judge (default: the working directory)")
	cmd.bind(fs, "target")
	fs.StringVar(
		&cmd.scope,
		"scope",
		"",
		"what the built-in governance step judges `changed|full` "+
			"(default: changed, which leaves the delegated linters to merge or full)",
	)
	fs.StringVar(
		&cmd.rng,
		"range",
		"",
		"commit range `BASE..HEAD` to judge (default: <target>..HEAD)",
	)
	fs.StringVar(&cmd.format, "format", "text", "report format `text|json`")
	fs.BoolVar(
		&cmd.isPrint,
		"print",
		false,
		"print the plan and where each step comes from; run nothing",
	)
}

func checkFormat(format string) error {
	if format != "text" && format != "json" {
		return fmt.Errorf("%w: --format must be text or json", command.ErrUsage)
	}
	return nil
}

func (cmd *Command) Run(
	ctx context.Context,
	out io.Writer,
	deps Collaborators,
	args []string,
) error {
	if len(args) > 0 {
		return fmt.Errorf("%w: gate takes no arguments", command.ErrUsage)
	}
	if err := checkFormat(cmd.format); err != nil {
		return err
	}
	if err := cmd.check(); err != nil {
		return err
	}
	cmd.byDefault = gateplan.ScopeChanged
	sess, err := prepare(deps, cmd.judgement, "", cmd.rng)
	if err != nil {
		return err
	}
	if cmd.isPrint {
		return sess.printed("gate").write(out, cmd.format)
	}
	rep, err := sess.execute(ctx, deps)
	if err != nil {
		return err
	}
	if err = writeReport(out, rep, cmd.format); err != nil {
		return err
	}
	return verdictError(rep)
}
