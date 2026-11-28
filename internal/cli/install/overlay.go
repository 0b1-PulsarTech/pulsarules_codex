package install

import (
	"fmt"
	"io"
	"os"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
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
