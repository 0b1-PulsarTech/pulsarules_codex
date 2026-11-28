package gitignore

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitexclude"
)

type Mode int

const (
	ModeGitignore Mode = iota
	ModeExclude
)

type Scope struct {
	InRepo bool
	Global bool
}

func ParseMode(value string, scope Scope) (Mode, error) {
	switch value {
	case "", "auto", "exclude":
		// A user directory is no repository, so no exclude file can cover it.
		if scope.InRepo && !scope.Global {
			return ModeExclude, nil
		}
		return ModeGitignore, nil
	case "gitignore":
		return ModeGitignore, nil
	}
	return ModeGitignore, fmt.Errorf(
		"%w %q: want auto, exclude or gitignore",
		ErrUnknownMode,
		value,
	)
}

func (mode Mode) Ensure(dir string, entries ...string) error {
	if mode == ModeGitignore {
		return Ensure(dir, entries...)
	}
	// A stale owned line is cleaned out, then the exclude file takes the paths instead.
	if _, err := Remove(dir, entries...); err != nil {
		return fmt.Errorf("drop owned ignore entries: %w", err)
	}
	if err := gitexclude.AddPaths(dir, entries...); err != nil {
		return fmt.Errorf("exclude entries in %q: %w", dir, err)
	}
	return nil
}
