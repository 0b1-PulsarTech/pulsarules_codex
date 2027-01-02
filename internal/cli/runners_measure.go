package cli

import (
	"fmt"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/posture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/tools"
)

func postureRunner(env flags.Environment) runner {
	cmd := &posture.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		if len(args) > 0 {
			return fmt.Errorf("%w: posture takes no arguments", command.ErrUsage)
		}
		return cmd.Run(os.Stdout, posture.Collaborators{
			Scope:         flags.Scope{}.WithEnv(env),
			XDGConfigHome: env.XDGConfigHome,
			Templates:     svc.Templates.FS,
		})
	}}
}

func toolsRunner(env flags.Environment) runner {
	cmd := &tools.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		return cmd.Run(os.Stdout, tools.Collaborators{
			Home: env.Home, ConfigDir: env.ConfigDir, Index: svc.Index,
			Tracker: env.TrackerServer, UserConfigDir: env.UserConfigDir,
		}, args)
	}}
}
