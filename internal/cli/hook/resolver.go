package hook

import (
	"path/filepath"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
)

func (cmd *Command) resolver(
	load func(root string) (*projectfile.File, error),
) func() *projectfacts.Resolver {
	root := cmd.env.ProjectDir
	if root == "" {
		return nil
	}
	// Opening the repository and loading the config wait for the first fact a hook asks for.
	return sync.OnceValue(func() *projectfacts.Resolver {
		in := projectfacts.InputsFor(root, cmd.env.FactsEnv())
		// The host script names its own config files; they join the ones the project layout implies.
		in.MCPFiles = append(in.MCPFiles, filepath.SplitList(cmd.env.MCPConfig)...)
		// A config that fails to load leaves the defaults: a hook never blocks on it.
		if file, err := load(root); err == nil {
			in.Config = file
		}
		return projectfacts.New(in)
	})
}
