package cli

import (
	"cmp"
	"context"
	"os"
	"os/signal"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/usercache"
)

func gateRunner(env flags.Environment) runner {
	cmd := &gate.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return cmd.Run(ctx, os.Stdout, gateCollaborators(svc, env), args)
	}}
}

func mergeRunner(env flags.Environment) runner {
	cmd := &gate.MergeCommand{}
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		return cmd.Run(ctx, os.Stdout, gateCollaborators(svc, env), args)
	}}
}

func gateCollaborators(svc bootstrap.Services, env flags.Environment) gate.Collaborators {
	self, err := os.Executable()
	if err != nil {
		self = ""
	}
	scratch, err := usercache.Dir()
	if err != nil {
		scratch = ""
	}
	return gate.Collaborators{
		ScratchRoot:    scratch,
		Overlays:       env.Overlays,
		Linter:         env.Linter,
		OpenRepository: svc.OpenRepository,
		LoadConfig: func(root string) (*projectfile.File, error) {
			return svc.Loader().Load(root, "", "")
		},
		Binary: cmp.Or(self, os.Args[0]),
	}
}
