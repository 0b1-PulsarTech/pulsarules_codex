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
		&cmd.stage,
		"stage",
		"",
		"what the run is for `merge|release` (default: merge); release runs go test with "+
			"-race -count=1 and governance on the whole repository",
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

func (cmd *Command) defaultScope() (gateplan.Scope, error) {
	switch gateplan.Stage(cmd.stage) {
	case "", gateplan.StageMerge:
		return gateplan.ScopeChanged, nil
	case gateplan.StageRelease:
		if gateplan.Scope(cmd.scope) == gateplan.ScopeChanged {
			return "", fmt.Errorf(
				"%w: release judges the whole repository and refuses --scope changed; "+
					"drop --scope or use --stage merge", command.ErrUsage,
			)
		}
		return gateplan.ScopeFull, nil
	}
	return "", fmt.Errorf("%w: --stage must be merge or release", command.ErrUsage)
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
	var err error
	if cmd.byDefault, err = cmd.defaultScope(); err != nil {
		return err
	}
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
