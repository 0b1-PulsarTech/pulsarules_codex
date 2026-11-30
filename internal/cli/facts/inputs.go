package facts

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/flags"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func envFor(env flags.Environment) projectfacts.Env {
	return projectfacts.Env{
		Home:            env.Home,
		ClaudeConfigDir: env.ConfigDir,
		CodexHome:       env.CodexHome,
		SkillsDir:       env.SkillsDir,
		OpenRepo: func(dir string) (projectfacts.Repository, error) {
			repo, err := vcs.Open(dir)
			if err != nil {
				return nil, fmt.Errorf("open repository: %w", err)
			}
			return repo, nil
		},
	}
}
