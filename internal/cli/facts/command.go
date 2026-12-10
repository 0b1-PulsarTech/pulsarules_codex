package facts

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

type Command struct {
	command.Project
}

type Collaborators struct {
	LoadFile func(root string) (*projectfile.File, error)
	Env      flags.Environment
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` to read facts from")
}

func (cmd *Command) Run(out io.Writer, deps Collaborators) error {
	root, err := filepath.Abs(cmd.ProjectDir())
	if err != nil {
		return fmt.Errorf("absolute project dir: %w", err)
	}
	if stat, statErr := os.Stat(root); statErr != nil || !stat.IsDir() {
		return fmt.Errorf("%w: project %q is not a directory", command.ErrUsage, cmd.ProjectDir())
	}
	file, err := deps.LoadFile(root)
	if err != nil {
		return fmt.Errorf("load project config: %w", err)
	}
	in := projectfacts.InputsFor(root, deps.Env.FactsEnv())
	in.Config = file
	cwd, _ := os.Getwd()
	res := projectfacts.New(in)
	if err = report(out, displayPath(root, cwd, deps.Env.Home), res); err != nil {
		return err
	}
	if err = writeTools(out, file, res); err != nil {
		return err
	}
	return writeListing(out, root)
}
