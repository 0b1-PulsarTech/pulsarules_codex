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
	command.Apply
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` to clean")
	cmd.BindApply(fs)
	cmd.BindLegacyAlias(fs, "write")
}

func (cmd *Command) Run(
	openRepository func() (*vcs.Repository, error),
	loadFile func(root string) (*projectfile.File, error),
) error {
	isApply, err := cmd.Enabled()
	if err != nil {
		return err
	}
	if notice := cmd.LegacyNotice(); notice != "" {
		_, _ = fmt.Fprintln(os.Stderr, "clean: "+notice)
	}
	how := inspecting()
	if isApply {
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
