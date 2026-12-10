package tools

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/toolsreport"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Command struct {
	command.Project
	since string
}

type Collaborators struct {
	Home      string
	ConfigDir string
	Index     *knowledge.Index
	// Tracker overrides the tracker server name of the project config.
	Tracker       string
	UserConfigDir string
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` whose transcripts are read")
	fs.StringVar(&cmd.since, "since", "", "only turns on or after `DATE` (YYYY-MM-DD)")
}

func (cmd *Command) Run(out io.Writer, deps Collaborators, args []string) error {
	if len(args) != 1 || args[0] != "report" {
		return fmt.Errorf("%w: want: tools report", command.ErrUsage)
	}
	since, err := time.ParseInLocation(
		time.DateOnly, cmp.Or(cmd.since, "1970-01-01"), time.Local,
	)
	if err != nil {
		return fmt.Errorf("%w: --since must be YYYY-MM-DD", command.ErrUsage)
	}
	project, err := filepath.Abs(cmd.ProjectDir())
	if err != nil {
		return fmt.Errorf("absolute project dir: %w", err)
	}
	base := cmp.Or(deps.ConfigDir, filepath.Join(deps.Home, ".claude"))
	turns, _, err := spend.Read(filepath.Join(base, "projects", transcript.Encode(project)), since)
	if err != nil {
		return fmt.Errorf("no transcripts for this project: %w", err)
	}
	declared := map[string]knowledge.Subagent{}
	for _, agent := range deps.Index.Subagents {
		declared[agent.ID] = agent
	}
	server, err := trackerServer(project, deps)
	if err != nil {
		return err
	}
	return toolsreport.WriteText(out, toolsreport.Build(turns, declared, server))
}

func trackerServer(project string, deps Collaborators) (string, error) {
	if deps.Tracker != "" {
		return deps.Tracker, nil
	}
	file, err := loader.New(registry.ConfigRules(), deps.UserConfigDir).Load(project, "", "")
	if err != nil {
		return "", fmt.Errorf("read the tracker name from the project config: %w", err)
	}
	return file.MCP.Names().Resolved().Server, nil
}
