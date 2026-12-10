package cli

import (
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/tools"
)

func toolsRunner(env flags.Environment) runner {
	cmd := &tools.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		return cmd.Run(os.Stdout, tools.Collaborators{
			Home: env.Home, ConfigDir: env.ConfigDir, Index: svc.Index,
			Tracker: env.TrackerServer, UserConfigDir: env.UserConfigDir,
		}, args)
	}}
}
