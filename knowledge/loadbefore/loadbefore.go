package loadbefore

import (
	"errors"
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/glob"
)

var (
	ErrBadGlob      = errors.New("bad load_before path glob")
	ErrEmptyCommand = errors.New("empty load_before command")
)

type Spec struct {
	Paths    []string `yaml:"paths,omitempty"`
	Commands []string `yaml:"commands,omitempty"`
}

func (spec Spec) IsEmpty() bool { return len(spec.Paths) == 0 && len(spec.Commands) == 0 }

func (spec Spec) Check() error {
	var errs []error
	for _, source := range spec.Paths {
		if _, err := glob.Compile(source); err != nil {
			errs = append(errs, fmt.Errorf("%w: %w", ErrBadGlob, err))
		}
	}
	for _, command := range spec.Commands {
		if len(strings.Fields(command)) == 0 {
			errs = append(errs, ErrEmptyCommand)
		}
	}
	return errors.Join(errs...)
}

func (spec Spec) MatchesPath(rel string) bool {
	// An absolute path outside the project still matches a pattern that starts with **.
	rel = strings.TrimPrefix(rel, "/")
	for _, source := range spec.Paths {
		pattern, err := glob.Compile(source)
		if err == nil && pattern.Match(rel) {
			return true
		}
	}
	return false
}

func (spec Spec) CommandWords() [][]string {
	words := make([][]string, 0, len(spec.Commands))
	for _, command := range spec.Commands {
		if fields := strings.Fields(command); len(fields) > 0 {
			words = append(words, fields)
		}
	}
	return words
}
