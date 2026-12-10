package components

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

var (
	ErrUnknown  = errors.New("unknown component")
	ErrEmpty    = errors.New("no components listed")
	ErrConflict = errors.New("component both listed and dropped")
)

type Set struct {
	Skills    bool
	Hooks     bool
	MCP       bool
	Subagents bool
	Rules     bool
	GitHooks  bool
	Listed    bool
}

func Names() []string {
	return []string{"skills", "hooks", "mcp", "subagents", "rules", "git-hooks"}
}

func Resolve(listed, dropped []string) (Set, error) {
	set := Set{
		Skills: true, Hooks: true, MCP: true, Subagents: true, Rules: true, GitHooks: true,
	}
	if listed != nil {
		var err error
		if set, err = fromList(listed); err != nil {
			return Set{}, err
		}
	}
	if conflict := slices.IndexFunc(dropped, func(name string) bool {
		return slices.Contains(listed, name)
	}); conflict >= 0 {
		return Set{}, fmt.Errorf("%w: %s", ErrConflict, dropped[conflict])
	}
	has := func(name string) bool { return !slices.Contains(dropped, name) }
	set.Hooks = set.Hooks && has("hooks")
	set.MCP = set.MCP && has("mcp")
	set.Subagents = set.Subagents && has("subagents")
	set.GitHooks = set.GitHooks && has("git-hooks")
	return set, nil
}

func fromList(listed []string) (Set, error) {
	if len(listed) == 0 {
		return Set{}, ErrEmpty
	}
	for _, name := range listed {
		if !slices.Contains(Names(), name) {
			return Set{}, fmt.Errorf(
				"%w %q (want %s)", ErrUnknown, name, strings.Join(Names(), ","),
			)
		}
	}
	has := func(name string) bool { return slices.Contains(listed, name) }
	return Set{
		Skills: has("skills"), Hooks: has("hooks"), MCP: has("mcp"),
		Subagents: has("subagents"), Rules: has("rules"), GitHooks: has("git-hooks"),
		Listed: true,
	}, nil
}
