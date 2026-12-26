package gate

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/integrate"
)

type MergeCommand struct {
	command.Apply
	judgement
	worktree     string
	keepWorktree bool
	format       string
	isPrint      bool
}

func (cmd *MergeCommand) ProjectDir() string {
	if cmd.worktree == "" {
		return "."
	}
	return cmd.worktree
}

func (cmd *MergeCommand) Bind(fs *flag.FlagSet) {
	cmd.bind(fs, "into")
	fs.StringVar(
		&cmd.scope,
		"scope",
		"",
		"merge always judges the whole repository, so it takes only `full`",
	)
	cmd.BindApply(fs)
	fs.StringVar(
		&cmd.worktree,
		"worktree",
		"",
		"`DIR` of the branch's worktree (default: the working directory)",
	)
	fs.BoolVar(
		&cmd.keepWorktree,
		"keep-worktree",
		false,
		"keep the branch's worktree after the merge",
	)
	fs.BoolVar(
		&cmd.isPrint,
		"print",
		false,
		"print the merge plan and where each step comes from; run nothing",
	)
	fs.StringVar(&cmd.format, "format", "text", "format of --print `text|json`")
}

func (cmd *MergeCommand) checkPrint(isApply bool) error {
	switch {
	case cmd.isPrint && isApply:
		return fmt.Errorf("%w: --print and --apply are mutually exclusive", command.ErrUsage)
	case !cmd.isPrint && cmd.format != "text":
		return fmt.Errorf("%w: --format needs --print", command.ErrUsage)
	}
	return checkFormat(cmd.format)
}

func (cmd *MergeCommand) Run(
	ctx context.Context,
	out io.Writer,
	deps Collaborators,
	args []string,
) error {
	isApply, err := cmd.Enabled()
	if err != nil {
		return err
	}
	if err = cmd.checkPrint(isApply); err != nil {
		return err
	}
	if len(args) != 1 {
		return fmt.Errorf("%w: merge takes exactly one branch", command.ErrUsage)
	}
	if err = cmd.check(); err != nil {
		return err
	}
	if gateplan.Scope(cmd.scope) == gateplan.ScopeChanged {
		return fmt.Errorf(
			"%w: merge judges the whole repository and refuses --scope changed; "+
				"run gate to judge only what changed", command.ErrUsage,
		)
	}
	cmd.byDefault = gateplan.ScopeFull
	branch := args[0]
	sess, err := prepare(deps, cmd.judgement, branch, "")
	if err != nil {
		return err
	}
	if current := gitValue(sess.root, "branch", "--show-current"); current != branch {
		return fmt.Errorf("%w: the worktree is on %q, not %q", command.ErrUsage, current, branch)
	}
	req := cmd.request(sess, branch)
	if cmd.isPrint {
		return sess.printedMerge(integrate.Steps(req)).write(out, cmd.format)
	}
	if err = integrate.Preflight(ctx, req); err != nil {
		return fmt.Errorf("merge %s into %s: %w", branch, req.Target, err)
	}
	if !isApply {
		return command.Write(out, planText(sess.plan, integrate.Steps(req)))
	}
	return cmd.apply(ctx, out, deps, req)
}

func (cmd *MergeCommand) request(sess session, branch string) integrate.Request {
	return integrate.Request{
		Dir: sess.root, Branch: branch, Target: sess.settings.Target,
		Strategy:       integrate.Strategy(sess.settings.MergeStrategy),
		Message:        sess.settings.MergeMessage,
		RemoveWorktree: sess.settings.RemoveWorktree && !cmd.keepWorktree,
	}
}

func (cmd *MergeCommand) apply(
	ctx context.Context, out io.Writer, deps Collaborators, req integrate.Request,
) error {
	prep, err := integrate.Prepare(ctx, req)
	if err != nil {
		return fmt.Errorf("merge %s into %s: %w", req.Branch, req.Target, err)
	}
	sess, err := prepare(deps, cmd.judgement, req.Branch, "")
	if err != nil {
		return err
	}
	rep, err := sess.execute(ctx, deps)
	if err != nil {
		return err
	}
	if err = command.Write(out, rep.Text()); err != nil {
		return err
	}
	if err = verdictError(rep); err != nil {
		note := summary(integrate.Outcome{Backups: prep.Backups()}, "")
		return errors.Join(err, command.Write(out, note+"not merged: the branch stays rebased\n"))
	}
	outcome, err := prep.Finish(ctx, req)
	if err != nil {
		return fmt.Errorf("merge %s into %s: %w", req.Branch, req.Target, err)
	}
	merged := gitValue(sess.commonDir, "log", "-1", "--format=%h %s", "refs/heads/"+req.Target)
	return command.Write(out, summary(outcome, merged))
}

func summary(outcome integrate.Outcome, merged string) string {
	var text strings.Builder
	for _, ref := range outcome.Backups {
		fmt.Fprintf(&text, "backup: %s\n", ref)
	}
	for _, warning := range outcome.Warnings {
		fmt.Fprintf(&text, "warning: %s\n", warning)
	}
	if merged != "" {
		fmt.Fprintf(&text, "merged: %s (%d commits)\n", merged, outcome.Count)
	}
	return text.String()
}
