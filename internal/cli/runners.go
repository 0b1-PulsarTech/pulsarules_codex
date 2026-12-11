package cli

import (
	"fmt"
	"os"

	delegated "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/bootstrap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/clean"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/commitlint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/corrections"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/evals"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/facts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/generate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/governance"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/hook"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/hookevents"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/install"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/list"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/packaging"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/pruneusermcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/spend"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/trust"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/uninstall"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/validate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp/ide"
)

func generateRunner(flags.Environment) runner {
	cmd := &generate.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.Index, svc.Renderer)
	}}
}

func validateRunner(env flags.Environment) runner {
	cmd := validate.New(env)
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.Index, svc.Templates, svc.Renderer, svc.Root)
	}}
}

func listRunner(flags.Environment) runner {
	cmd := list.New(list.Sources{
		Catalog:     registry.Catalog,
		Presets:     config.Presets,
		Formats:     delegated.Formats,
		PresetParam: config.PresetParam,
	})
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		return cmd.Run(svc.Index, args)
	}}
}

func installRunner(env flags.Environment) runner {
	cmd := install.New(env)
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.Index, svc.Templates, svc.Renderer, svc.Targets)
	}}
}

func uninstallRunner(env flags.Environment) runner {
	cmd := uninstall.New(env)
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.Index, svc.Targets)
	}}
}

func pruneUserMCPRunner(env flags.Environment) runner {
	cmd := pruneusermcp.New(env, ide.ExecClaude{})
	return runner{command: cmd, run: func(_ bootstrap.Services, args []string) error {
		if len(args) > 0 {
			return fmt.Errorf("%w: prune-user-mcp takes no arguments", command.ErrUsage)
		}
		return cmd.Run(os.Stdout)
	}}
}

func packageRunner(flags.Environment) runner {
	cmd := &packaging.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.Index, svc.Renderer)
	}}
}

func commitlintRunner(flags.Environment) runner {
	cmd := &commitlint.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.OpenRepository, svc.Index, svc.LoadCatalog, svc.Loader)
	}}
}

func governanceRunner(env flags.Environment) runner {
	cmd := governance.New(env)
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		return cmd.Run(svc.OpenRepository, svc.Index, svc.LoadCatalog, svc.Loader)
	}}
}

func cleanRunner(flags.Environment) runner {
	cmd := &clean.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		load := func(root string) (*projectfile.File, error) {
			return svc.Loader().Load(root, "", "")
		}
		return cmd.Run(svc.OpenRepository, load)
	}}
}

func trustRunner(flags.Environment) runner {
	cmd := &trust.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		if len(args) > 0 {
			return fmt.Errorf("%w: trust takes no arguments", command.ErrUsage)
		}
		return cmd.Run(os.Stdout, svc.OpenRepository, svc.Loader)
	}}
}

func factsRunner(env flags.Environment) runner {
	cmd := &facts.Command{}
	return runner{command: cmd, run: func(svc bootstrap.Services, _ []string) error {
		load := func(root string) (*projectfile.File, error) {
			return svc.Loader().Load(root, "", "")
		}
		return cmd.Run(os.Stdout, facts.Collaborators{LoadFile: load, Env: env})
	}}
}

func hookEventsRunner(flags.Environment) runner {
	cmd := &hookevents.Command{}
	return runner{command: cmd, run: func(_ bootstrap.Services, _ []string) error {
		return cmd.Run(os.Stdout, os.TempDir())
	}}
}

func correctionsRunner(env flags.Environment) runner {
	cmd := &corrections.Command{}
	return runner{command: cmd, run: func(_ bootstrap.Services, _ []string) error {
		return cmd.Run(os.Stdout, corrections.Collaborators{
			Home: env.Home, ConfigDir: env.ConfigDir,
			Known: corrections.KnownFrom(registry.Catalog()),
		})
	}}
}

func spendRunner(env flags.Environment) runner {
	cmd := &spend.Command{}
	return runner{command: cmd, run: func(_ bootstrap.Services, _ []string) error {
		return cmd.Run(os.Stdout, spend.Collaborators{
			Home: env.Home, ConfigDir: env.ConfigDir, UserConfigDir: env.UserConfigDir,
			StateDir: os.TempDir(), Err: os.Stderr,
		})
	}}
}

func evalsRunner(flags.Environment) runner {
	cmd := &evals.Command{}
	return runner{command: cmd, run: func(_ bootstrap.Services, _ []string) error {
		return cmd.Run()
	}}
}

func hookRunner(env flags.Environment) runner {
	cmd := hook.New(env)
	return runner{command: cmd, run: func(svc bootstrap.Services, args []string) error {
		return cmd.Run(hook.Collaborators{
			Index:       svc.Index,
			Templates:   svc.Templates,
			OpenLogger:  svc.OpenLogger,
			LoadCatalog: svc.LoadCatalog,
			Loader:      svc.Loader,
		}, args)
	}}
}
