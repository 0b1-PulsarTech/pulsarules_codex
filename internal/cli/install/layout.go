package install

import (
	"fmt"
	"io"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/projectfacts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/trackername"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func applySelectedLayout(
	cmd *Command,
	file *projectfile.File,
	idx *knowledge.Index,
	console *prompter,
) error {
	layout := cmd.layout
	if layout == "" {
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

func fileLayout(file *projectfile.File, idx *knowledge.Index) string {
	// A layout named in the project file may predate its install profile, so it is skipped.
	if file == nil || !hasProfile(idx, file.Layout) {
		return ""
	}
	return file.Layout
}

func profileIDs(layout string, file *projectfile.File, idx *knowledge.Index) []string {
	const errorsNamedProfile = "errors-named"
	var ids []string
	if layout != "" {
		ids = append(ids, layout)
	}
	isStrict := file != nil && file.Preset == config.PresetStrict
	if isStrict && layout != config.PresetStrict && hasProfile(idx, config.PresetStrict) {
		ids = append(ids, config.PresetStrict)
	}
	isNamed := file != nil && config.Errors(file.Errors).IsNamedResult()
	if isNamed && hasProfile(idx, errorsNamedProfile) {
		ids = append(ids, errorsNamedProfile)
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

func trackerConfig(cfg installConfig, facts installFacts) (bool, trackername.Names) {
	// The opt-in lives in a project file, so a user-level install has nothing to read it from.
	if cfg.global {
		return false, trackername.Names{}
	}
	entry := entryOf(facts.file)
	return entry.Tracker, entry.Names()
}

func mcpConfig(cfg installConfig, facts installFacts) (mcpserver.Settings, []string) {
	// A user-level install has no project file and no modules to list.
	if cfg.global {
		return nil, nil
	}
	languages, err := facts.res.Languages()
	if err != nil {
		return entryOf(facts.file).Settings(), nil
	}
	return entryOf(facts.file).Settings(), languages.Modules.Roots(language.Go)
}

type installFacts struct {
	file     *projectfile.File
	in       projectfacts.Inputs
	res      *projectfacts.Resolver
	override []string
}

func loadFacts(cmd *Command, cfg installConfig, warn io.Writer) installFacts {
	// A user-level install belongs to no project, so there is no file to read and nothing to scan.
	var file *projectfile.File
	if !cfg.global {
		file = loadProjectFile(cfg.absBase, cmd.env.UserConfigDir, warn)
	}
	in := projectfacts.InputsFor(cfg.absBase, cmd.env.FactsEnv())
	in.Config = file
	in.Override = cmd.languages
	return installFacts{file: file, in: in, res: projectfacts.New(in), override: cmd.languages}
}

func loadProjectFile(base, userConfigDir string, warn io.Writer) *projectfile.File {
	rules := registry.ConfigRules()
	file, err := loader.New(rules, userConfigDir).Load(base, "", "")
	if err == nil {
		return file
	}
	if userConfigDir == "" {
		warnIgnored(warn, "project", err)
		return nil
	}
	// A bad user layer must not drop the project's own keys, so retry without it.
	bare, projectErr := loader.New(rules, "").Load(base, "", "")
	if projectErr == nil {
		warnIgnored(warn, "user", err)
		return bare
	}
	if err.Error() != projectErr.Error() {
		warnIgnored(warn, "user", userFault(rules, base, userConfigDir, err))
	}
	// Install only wants skills; governance reports a broken file when it runs.
	warnIgnored(warn, "project", projectErr)
	return nil
}

func userFault(rules projectfile.Rules, base, userConfigDir string, joined error) error {
	_, err := loader.New(rules, "").Load(base, loader.UserFile(userConfigDir), "")
	if err == nil {
		return joined
	}
	return err
}

func warnIgnored(warn io.Writer, layer string, err error) {
	_, _ = fmt.Fprintf(warn, "ignoring %s config: %s\n", layer, printable.Line(err.Error()))
}

func entryOf(file *projectfile.File) projectfile.MCPEntry {
	if file == nil {
		return projectfile.MCPEntry{}
	}
	return file.MCP
}
