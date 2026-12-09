package trust

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	record "github.com/0b1-PulsarTech/pulsarules_codex/internal/config/trust"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type Command struct {
	command.Project
	command.Apply
	config string
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` whose delegated commands to trust")
	fs.StringVar(&cmd.config, "config", "",
		"config file `PATH` to trust, read as governance --config reads it (default: all layers)")
	cmd.BindApply(fs)
}

func (cmd *Command) Run(
	out io.Writer,
	openRepository func() (*vcs.Repository, error),
	newLayered func() *loader.Layered,
) error {
	isApply, err := cmd.Enabled()
	if err != nil {
		return err
	}
	root := cmd.ProjectDir()
	repo, err := openRepository()
	switch {
	case err == nil:
		root = repo.Root()
	case !errors.Is(err, vcs.ErrNoRepository):
		return fmt.Errorf("open repository: %w", err)
	}
	layered := newLayered()
	plan, err := layered.TrustPlan(root, cmd.config)
	if err != nil {
		return fmt.Errorf("plan trust: %w", err)
	}
	applied := 0
	if isApply && !plan.IsTrusted() {
		if err = layered.Grant(plan); err != nil {
			return fmt.Errorf("apply trust: %w", err)
		}
		applied = len(plan.Commands)
	}
	return say(out, describe(plan, isApply, applied))
}

func describe(plan record.Plan, isApply bool, applied int) string {
	const pinLimit = "a grant pins each argv and the content of every argument that names a" +
		" regular file inside the work tree; it does not pin what an interpreter, make or go run" +
		" loads from there, so review those files too\n"
	var text strings.Builder
	candidates := 0
	if !plan.IsTrusted() {
		candidates = len(plan.Commands)
	}
	fmt.Fprintf(&text, "status=%s candidates=%d applied=%d\n", plan.Status, candidates, applied)
	for _, entry := range plan.Commands {
		quoted := make([]string, 0, len(entry.Run))
		for _, arg := range entry.Run {
			quoted = append(quoted, strconv.Quote(arg))
		}
		fmt.Fprintf(&text, "command id=%s dir=%s format=%s run=[%s]\n", strconv.Quote(entry.ID),
			strconv.Quote(entry.Dir), strconv.Quote(entry.Format), strings.Join(quoted, " "))
	}
	if len(plan.Commands) > 0 {
		text.WriteString(pinLimit)
	}
	switch {
	case errors.Is(plan.StoreErr, record.ErrBadStore):
		text.WriteString(
			"the trust record is unreadable; --apply keeps a .bak copy and replaces it\n",
		)
	case plan.StoreErr != nil:
		text.WriteString(plan.StoreFault() + "\n")
	}
	if candidates > 0 && !isApply {
		text.WriteString("review the commands above, then run: pulsarules_cli trust --apply\n")
	}
	return text.String()
}

func say(out io.Writer, text string) error {
	if _, err := io.WriteString(out, text); err != nil {
		return fmt.Errorf("print: %w", err)
	}
	return nil
}
