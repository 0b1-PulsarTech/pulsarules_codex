package spend

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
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

	flags       *flag.FlagSet
	cost        bool
	compliance  bool
	allProjects bool
	cache       bool
	host        string
}

type Collaborators struct {
	Home          string
	ConfigDir     string
	UserConfigDir string
	StateDir      string
	Err           io.Writer
}

func (deps Collaborators) claudeDir() string {
	return cmp.Or(deps.ConfigDir, filepath.Join(deps.Home, ".claude"))
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	const defaultTop = 3

	cmd.flags = fs
	cmd.BindProject(fs, "project `DIR` whose transcripts are measured")
	fs.StringVar(&cmd.since, "since", "", "only turns on or after `DATE` (YYYY-MM-DD)")
	fs.StringVar(
		&cmd.by,
		"by",
		string(spend.BySession),
		"group by `session|agent|skill|tool|command`",
	)
	fs.StringVar(&cmd.format, "format", "text", "output format `text|json`")
	fs.IntVar(&cmd.top, "top", defaultTop, "star the `N` biggest rows")
	fs.BoolVar(&cmd.cost, "cost", false, "price the tokens per model (USD, built-in rates)")
	fs.BoolVar(
		&cmd.compliance,
		"compliance",
		false,
		"judge what agents did after a steer or a whole read",
	)
	fs.BoolVar(
		&cmd.allProjects,
		"all-projects",
		false,
		"with --compliance, every project of the host",
	)
	cmd.bindCache(fs)
}

func (cmd *Command) Run(out io.Writer, deps Collaborators) error {
	if err := cmd.validate(); err != nil {
		return err
	}
	project, err := filepath.Abs(cmd.ProjectDir())
	if err != nil {
		return fmt.Errorf("absolute project dir: %w", err)
	}
	base := deps.claudeDir()
	since, _ := time.ParseInLocation(time.DateOnly, cmd.since, time.Local)
	if cmd.compliance {
		return cmd.runCompliance(out, deps, project, since)
	}
	if cmd.cache {
		return cmd.runCache(out, deps, project, since)
	}
	turns, skipped, err := spend.Read(
		filepath.Join(base, "projects", transcript.Encode(project)), since,
	)
	if err != nil {
		return fmt.Errorf("no transcripts for this project: %w", err)
	}
	var unpriced int
	if cmd.cost {
		rates, rateErr := loadRates(deps.UserConfigDir)
		if rateErr != nil {
			return rateErr
		}
		builtin, builtinErr := spend.Builtin()
		if builtinErr != nil {
			return fmt.Errorf("built-in rates: %w", builtinErr)
		}
		turns, unpriced = spend.Price(turns, builtin.Merge(rates))
	}
	result := spend.Group(turns, spend.Dimension(cmd.by), cmd.top)
	result.Skipped, result.Priced, result.Unpriced = skipped, cmd.cost, unpriced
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
		string(spend.ByCommand),
	}
	if !slices.Contains(dimensions, cmd.by) {
		return fmt.Errorf(
			"%w: --by must be session, agent, skill, tool or command",
			command.ErrUsage,
		)
	}
	if err := cmd.rejectIgnoredWithCompliance(); err != nil {
		return err
	}
	if err := cmd.validateCache(); err != nil {
		return err
	}
	if cmd.allProjects && !cmd.compliance {
		return fmt.Errorf("%w: --all-projects needs --compliance", command.ErrUsage)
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

func (cmd *Command) rejectIgnoredWithCompliance() error {
	if !cmd.compliance || cmd.flags == nil {
		return nil
	}
	var ignored []string
	cmd.flags.Visit(func(set *flag.Flag) {
		if slices.Contains([]string{"by", "cost", "top", "format"}, set.Name) {
			ignored = append(ignored, "--"+set.Name)
		}
	})
	if len(ignored) > 0 {
		return fmt.Errorf(
			"%w: --compliance takes no %s", command.ErrUsage, strings.Join(ignored, ", "),
		)
	}
	return nil
}
