package flags

import (
	"flag"
	"fmt"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
)

type Coordinator struct {
	Dir     string
	Tracker string
}

func (coordinator *Coordinator) Bind(fs *flag.FlagSet) {
	fs.StringVar(
		&coordinator.Dir, "coordinator-dir", "",
		"with --global: run the tracker-only coordinator hook profile for sessions in a "+
			"directory under `DIR`",
	)
	fs.StringVar(
		&coordinator.Tracker, "coordinator-tracker", "",
		"with --coordinator-dir: the tracker MCP server `NAME`; a server named NAME-<project> "+
			"in the session's MCP config is the tracker, and <project> the synced project",
	)
}

func (coordinator *Coordinator) Setting(global bool) (hookset.Coordinator, error) {
	setting := hookset.Coordinator(*coordinator)
	switch {
	case setting == hookset.Coordinator{}:
		return setting, nil
	case !global:
		return hookset.Coordinator{}, fmt.Errorf(
			"%w: --coordinator-dir needs --global",
			command.ErrUsage,
		)
	case setting.Dir == "" || setting.Tracker == "":
		return hookset.Coordinator{}, fmt.Errorf(
			"%w: --coordinator-dir and --coordinator-tracker go together", command.ErrUsage,
		)
	case !filepath.IsAbs(setting.Dir) || filepath.Dir(filepath.Clean(setting.Dir)) == filepath.Clean(setting.Dir):
		return hookset.Coordinator{}, fmt.Errorf(
			"%w: --coordinator-dir must be an absolute path below the root",
			command.ErrUsage,
		)
	case !trackername.ValidServer(setting.Tracker):
		return hookset.Coordinator{}, fmt.Errorf(
			"%w: --coordinator-tracker is not a valid MCP server name", command.ErrUsage,
		)
	}
	setting.Dir = filepath.Clean(setting.Dir)
	return setting, nil
}
