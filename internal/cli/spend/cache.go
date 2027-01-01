package spend

import (
	"cmp"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/spend"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/transcript"
)

const (
	hostClaude = "claude"
	hostCodex  = "codex"
)

func (cmd *Command) bindCache(fs *flag.FlagSet) {
	fs.BoolVar(&cmd.cache, "cache", false, "show per session how often the cached prompt was lost")
	fs.StringVar(&cmd.host, "host", hostClaude, "with --cache, the agent to read `claude|codex`")
}

func (cmd *Command) runCache(
	out io.Writer, deps Collaborators, project string, since time.Time,
) error {
	var turns []spend.Turn
	var err error
	if cmd.host == hostCodex {
		base := cmp.Or(os.Getenv("CODEX_HOME"), filepath.Join(deps.Home, ".codex"))
		turns, err = spend.ReadCodex(filepath.Join(base, "sessions"), project, since)
	} else {
		dir := filepath.Join(deps.claudeDir(), "projects", transcript.Encode(project))
		turns, _, err = spend.Read(dir, since)
	}
	if err != nil {
		return fmt.Errorf("no transcripts for this project: %w", err)
	}
	return spend.WriteCache(out, spend.CacheRows(turns))
}

func (cmd *Command) validateCache() error {
	if cmd.flags == nil {
		return nil
	}
	var clash []string
	cmd.flags.Visit(func(set *flag.Flag) {
		if slices.Contains([]string{"by", "cost", "top", "format", "compliance"}, set.Name) {
			clash = append(clash, "--"+set.Name)
		}
	})
	switch {
	case cmd.cache && len(clash) > 0:
		return fmt.Errorf("%w: --cache takes no %s", command.ErrUsage, strings.Join(clash, ", "))
	case !cmd.cache && cmd.host != hostClaude:
		return fmt.Errorf("%w: --host needs --cache", command.ErrUsage)
	case cmd.host != hostClaude && cmd.host != hostCodex:
		return fmt.Errorf("%w: --host must be claude or codex", command.ErrUsage)
	}
	return nil
}
