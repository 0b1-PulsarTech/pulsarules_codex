package install

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/mcpconfig"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func applySelectedLayout(
	cmd *Command,
	cfg installConfig,
	idx *knowledge.Index,
	console *prompter,
) error {
	layout := cmd.layout
	var file *projectfile.File
	if layout == "" {
		file = projectFile(cfg, os.Stderr)
		layout = fileLayout(file, idx)
	}
	if cmd.interactive && layout == "" {
		layout = promptLayout(idx, console)
	}
	ids := profileIDs(layout, file, idx)
	if len(ids) == 0 {
		return nil
	}
	if err := idx.ApplyProfiles(ids); err != nil {
		return fmt.Errorf("apply profiles: %w", err)
	}
	for _, id := range ids {
		_, _ = fmt.Printf("applied layout profile %q\n", id)
	}
	return nil
}

func projectFile(cfg installConfig, warn io.Writer) *projectfile.File {
	if cfg.global {
		return nil
	}
	file, err := loader.New(registry.ConfigRules(), "").Load(cfg.absBase, "", "")
	if err != nil {
		// Install only wants skills; governance reports a broken file when it runs.
		_, _ = fmt.Fprintf(warn, "ignoring project config: %s\n", printable.Line(err.Error()))
		return nil
	}
	return file
}

func fileLayout(file *projectfile.File, idx *knowledge.Index) string {
	// A layout named in the project file may predate its install profile, so it is skipped.
	if file == nil || !hasProfile(idx, file.Layout) {
		return ""
	}
	return file.Layout
}

func profileIDs(layout string, file *projectfile.File, idx *knowledge.Index) []string {
	var ids []string
	if layout != "" {
		ids = append(ids, layout)
	}
	isStrict := file != nil && file.Preset == config.PresetStrict
	if isStrict && layout != config.PresetStrict && hasProfile(idx, config.PresetStrict) {
		ids = append(ids, config.PresetStrict)
	}
	return ids
}

func hasProfile(idx *knowledge.Index, id string) bool {
	return slices.ContainsFunc(idx.Profiles, func(profile knowledge.Profile) bool {
		return profile.ID == id
	})
}

func promptLayout(idx *knowledge.Index, console *prompter) string {
	if len(idx.Profiles) == 0 {
		return ""
	}
	printProfiles(console.out, idx.Profiles)
	return console.ask("layout> ")
}

func printProfiles(out io.Writer, profiles []knowledge.Profile) {
	_, _ = fmt.Fprintln(out, "Available layout profiles (press Enter to skip):")
	for _, profile := range profiles {
		_, _ = fmt.Fprintf(
			out,
			"  %s [%s] - %s\n",
			printable.Line(profile.ID),
			printable.Line(profile.Axis),
			printable.Line(profile.Description),
		)
	}
}

func trackerConfig(cmd *Command, cfg installConfig) (bool, trackername.Names) {
	// The opt-in lives in a project file, so a user-level install has nothing to read it from.
	if cfg.global {
		return false, trackername.Names{}
	}
	entry := mcpconfig.Load(cfg.absBase, cmd.env.UserConfigDir, os.Stderr)
	return entry.Tracker, entry.Names()
}
