package clean

import (
	"flag"
	"fmt"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

type Command struct {
	command.Project
	write bool
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` to clean")
	fs.BoolVar(&cmd.write, "write", false, "rewrite files instead of only reporting")
}

func (cmd *Command) Run(
	openRepository func() (*vcs.Repository, error),
	loadFile func(root string) (*projectfile.File, error),
) error {
	// Only --write mutates; the dangerous path is the one a caller has to ask for.
	how := inspecting()
	if cmd.write {
		how = rewriting()
	}
	repo, err := command.OptionalRepository(openRepository)
	if err != nil {
		return err
	}
	file, err := loadFile(cmd.ProjectDir())
	if err != nil {
		return fmt.Errorf("load project config: %w", err)
	}
	var skipDirs []string
	if file != nil {
		skipDirs = file.SkipDirs
	}
	return sweep(os.Stdout, cmd.ProjectDir(), how, repo, skipDirs)
}
