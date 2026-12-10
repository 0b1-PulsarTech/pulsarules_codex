package spend

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

type Command struct {
	command.Project
	since  string
	by     string
	format string
	top    int
}

type Collaborators struct {
	Home      string
	ConfigDir string
	Err       io.Writer
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	const defaultTop = 3

	cmd.BindProject(fs, "project `DIR` whose transcripts are measured")
	fs.StringVar(&cmd.since, "since", "", "only turns on or after `DATE` (YYYY-MM-DD)")
	fs.StringVar(&cmd.by, "by", string(spend.BySession), "group by `session|agent|skill|tool`")
	fs.StringVar(&cmd.format, "format", "text", "output format `text|json`")
	fs.IntVar(&cmd.top, "top", defaultTop, "star the `N` biggest rows")
}

func (cmd *Command) Run(out io.Writer, deps Collaborators) error {
	if err := cmd.validate(); err != nil {
		return err
	}
	project, err := filepath.Abs(cmd.ProjectDir())
	if err != nil {
		return fmt.Errorf("absolute project dir: %w", err)
	}
	base := cmp.Or(deps.ConfigDir, filepath.Join(deps.Home, ".claude"))
	since, _ := time.ParseInLocation(time.DateOnly, cmd.since, time.Local)
	turns, skipped, err := spend.Read(
		filepath.Join(base, "projects", transcript.Encode(project)), since,
	)
	if err != nil {
		return fmt.Errorf("no transcripts for this project: %w", err)
	}
	result := spend.Group(turns, spend.Dimension(cmd.by), cmd.top)
	result.Skipped = skipped
	if skipped > 0 {
		if _, werr := fmt.Fprintf(
			cmp.Or[io.Writer](
				deps.Err,
				io.Discard,
			),
			"spend: skipped %d malformed transcript lines\n",
			skipped,
		); werr != nil {
			return fmt.Errorf("write warning: %w", werr)
		}
	}
	if cmd.format == "json" {
		return spend.WriteJSON(out, result)
	}
	return spend.WriteText(out, result)
}

func (cmd *Command) validate() error {
	dimensions := []string{
		string(spend.BySession), string(spend.ByAgent), string(spend.BySkill), string(spend.ByTool),
	}
	if !slices.Contains(dimensions, cmd.by) {
		return fmt.Errorf("%w: --by must be session, agent, skill or tool", command.ErrUsage)
	}
	if cmd.top < 0 {
		return fmt.Errorf("%w: --top must not be negative", command.ErrUsage)
	}
	if cmd.format != "text" && cmd.format != "json" {
		return fmt.Errorf("%w: --format must be text or json", command.ErrUsage)
	}
	if _, err := time.Parse(time.DateOnly, cmp.Or(cmd.since, "1970-01-01")); err != nil {
		return fmt.Errorf("%w: --since must be YYYY-MM-DD", command.ErrUsage)
	}
	return nil
}
