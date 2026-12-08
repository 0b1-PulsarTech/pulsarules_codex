package install

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/overlay"
)

func applyOverlays(cmd *Command, projectRoot string, idx *knowledge.Index, warn io.Writer) error {
	if cmd.global {
		projectRoot = ""
	}
	specs := overlay.Specs(cmd.overlays, cmd.env.Overlays)
	manifests, err := overlay.Apply(idx, specs, cmd.env.UserConfigDir, projectRoot)
	if err != nil {
		return fmt.Errorf("apply overlays: %w", err)
	}
	for _, manifest := range manifests {
		warnUnsetEnv(warn, manifest)
	}
	return nil
}

func subagentModels(
	cfg installConfig, facts installFacts, userConfigDir string, warn io.Writer,
) subagent.Models {
	file := facts.file
	if cfg.global && userConfigDir != "" {
		file = userOnlyFile(userConfigDir, warn)
	}
	if file == nil {
		return nil
	}
	return file.Subagents.TierModels()
}

func userOnlyFile(userConfigDir string, warn io.Writer) *projectfile.File {
	explicit := loader.UserFile(userConfigDir)
	if _, err := os.Stat(explicit); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	file, err := loader.New(registry.ConfigRules(), "").Load("", explicit, "")
	if err != nil {
		warnIgnored(warn, "user", err)
		return nil
	}
	return file
}

func warnUnsetEnv(out io.Writer, manifest knowledge.OverlayManifest) {
	// Only the name is printed: a value is private and never leaves the environment.
	for _, name := range manifest.Env {
		if os.Getenv(name) == "" {
			_, _ = fmt.Fprintf(
				out,
				"warning: overlay %q needs environment variable %s, which is not set\n",
				printable.Line(manifest.Name), name,
			)
		}
	}
}
