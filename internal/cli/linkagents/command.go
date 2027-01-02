package linkagents

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/agents"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/agentslink"
)

type Command struct {
	command.Project
	command.Apply
	isHere bool
}

func (cmd *Command) Bind(set *flag.FlagSet) {
	cmd.BindProject(set, "project `DIR` whose AGENTS.md the worktrees link to")
	set.BoolVar(&cmd.isHere, "here", false, "only the current worktree")
	cmd.BindApply(set)
}

func (*Command) Standalone() {}

func (cmd *Command) Run(out io.Writer, userClaudeDir string) error {
	isApply, err := cmd.Enabled()
	if err != nil {
		return err
	}
	scope := agentslink.ScopeAll
	if cmd.isHere {
		scope = agentslink.ScopeHere
	}
	links, err := agentslink.Plan(context.Background(), cmd.ProjectDir(), scope)
	if err != nil {
		return fmt.Errorf("plan links: %w", err)
	}
	applied := 0
	if isApply {
		applied, err = agentslink.Apply(links)
	}
	if writeErr := command.Write(out, describe(links, userClaudeDir, applied)); writeErr != nil {
		return errors.Join(err, writeErr)
	}
	if err != nil {
		return fmt.Errorf("apply links: %w", err)
	}
	return nil
}

func describe(links []agentslink.Link, userClaudeDir string, applied int) string {
	// A CLAUDE.md near a linked file keeps Claude Code from reading it.
	const hidden = "hidden"
	candidates := 0
	var lines strings.Builder
	for _, link := range links {
		state, detail := string(link.State), link.Detail
		switch link.State {
		case agentslink.StateLink, agentslink.StateRelink, agentslink.StateLinked:
			if link.State != agentslink.StateLinked {
				candidates++
			}
			if by := hiddenBy(filepath.Dir(link.Path), userClaudeDir); by != "" {
				state, detail = hidden, "hidden from Claude Code by "+by
			}
		}
		fmt.Fprintf(&lines, "state=%s path=%q", state, link.Path)
		if detail != "" {
			fmt.Fprintf(&lines, " detail=%q", detail)
		}
		lines.WriteByte('\n')
	}
	return fmt.Sprintf("candidates=%d applied=%d\n", candidates, applied) + lines.String()
}

func hiddenBy(dir, userClaudeDir string) string {
	shadows, err := agents.Shadows(dir, userClaudeDir)
	if err != nil {
		return err.Error()
	}
	paths := make([]string, len(shadows))
	for index, shadow := range shadows {
		paths[index] = shadow.Path
	}
	return strings.Join(paths, ", ")
}
