package cli

import (
	"fmt"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/linkagents"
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

func linkAgentsRunner(env flags.Environment) runner {
	cmd := &linkagents.Command{}
	return runner{command: cmd, run: func(_ bootstrap.Services, args []string) error {
		if len(args) > 0 {
			return fmt.Errorf("%w: link-agents takes no arguments", command.ErrUsage)
		}
		userClaudeDir, err := flags.UserClaudeDir(flags.Scope{}.WithEnv(env))
		if err != nil {
			return fmt.Errorf("locate claude: %w", err)
		}
		return cmd.Run(os.Stdout, userClaudeDir)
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
