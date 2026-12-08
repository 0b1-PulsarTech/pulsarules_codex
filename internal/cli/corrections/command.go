package corrections

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/correction"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

type Command struct {
	command.Project
	since      string
	format     string
	minCount   int
	threshold  float64
	noExcerpts bool
}

type Collaborators struct {
	Home      string
	ConfigDir string
	Known     []correction.Known
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	cmd.BindProject(fs, "project `DIR` whose transcripts are mined")
	fs.StringVar(&cmd.since, "since", "", "only messages on or after `DATE` (YYYY-MM-DD)")
	fs.StringVar(&cmd.format, "format", "text", "output format `text|json`")
	fs.IntVar(&cmd.minCount, "min-count", correction.DefaultMinCount,
		"smallest cluster to report, `N` messages")
	fs.Float64Var(&cmd.threshold, "threshold", correction.DefaultThreshold,
		"cluster similarity `F` in (0, 1]")
	fs.BoolVar(&cmd.noExcerpts, "no-excerpts", false, "omit the user text excerpts")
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
	messages, err := transcript.Read(
		filepath.Join(base, "projects", transcript.Encode(project)), cmd.since,
	)
	if err != nil {
		return fmt.Errorf("no transcripts for this project: %w", err)
	}
	result := correction.Mine(messages, correction.Options{
		Threshold: cmd.threshold, MinCount: cmd.minCount, Home: deps.Home, Known: deps.Known,
	})
	if cmd.format == "json" {
		return correction.WriteJSON(out, result, cmd.noExcerpts)
	}
	return correction.WriteText(out, result, cmd.noExcerpts)
}

func (cmd *Command) validate() error {
	if cmd.format != "text" && cmd.format != "json" {
		return fmt.Errorf("%w: --format must be text or json", command.ErrUsage)
	}
	if _, err := time.Parse(time.DateOnly, cmp.Or(cmd.since, "1970-01-01")); err != nil {
		return fmt.Errorf("%w: --since must be YYYY-MM-DD", command.ErrUsage)
	}
	if cmd.minCount < 1 {
		return fmt.Errorf("%w: --min-count must be at least 1", command.ErrUsage)
	}
	if cmd.threshold <= 0 || cmd.threshold > 1 {
		return fmt.Errorf("%w: --threshold must be in (0, 1]", command.ErrUsage)
	}
	return nil
}
