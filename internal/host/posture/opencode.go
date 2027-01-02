package posture

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/jsondoc"
)

const instructionsKey = "instructions"

type config struct {
	path    string
	held    file
	entries []string
	hasKey  bool
	err     error
}

func readConfigs(dir string) []config {
	var found []config
	// openCode joins the lists of these two, and reads no other global file.
	for _, name := range []string{"opencode.jsonc", "opencode.json"} {
		one := config{path: filepath.Join(dir, name)}
		one.held, one.err = inspect(one.path)
		if one.err == nil && !one.held.exists {
			continue
		}
		if one.err == nil {
			one.entries, one.hasKey, one.err = jsondoc.ListEntries(
				one.held.content, instructionsKey,
			)
		}
		found = append(found, one)
	}
	return found
}

func (read reader) opencode(homes Homes, intent Intent) []Step {
	own := filepath.Join(homes.Opencode, ownName)
	configs := readConfigs(homes.Opencode)
	if intent == IntentRemove {
		rule := read.own(HostOpencode, own, nil, intent)
		return append([]Step{rule}, read.unwiring(configs, own)...)
	}
	var entries []string
	for _, one := range configs {
		entries = append(entries, one.entries...)
	}
	rule := read.own(HostOpencode, own, read.opencodeMemory(homes, entries), intent)
	// The list points at our file, so it changes only when that file is ours to change.
	if rule.Action == ActionPresent || rule.Action == ActionBlocked {
		return []Step{rule}
	}
	return []Step{rule, read.wiring(configs, own)}
}

func (read reader) wiring(configs []config, own string) Step {
	chosen := config{path: filepath.Join(filepath.Dir(own), "opencode.json")}
	if len(configs) > 0 {
		chosen = configs[0]
	}
	for _, one := range configs {
		for _, entry := range one.entries {
			if read.expand(entry) == own {
				return Step{
					Host: HostOpencode, Path: one.path, Action: ActionNone, Detail: "up to date",
				}
			}
		}
		if one.hasKey && chosen.err == nil && !chosen.hasKey {
			chosen = one
		}
	}
	quoted, _ := json.Marshal(own)
	line := `"` + instructionsKey + `": [` + string(quoted) + `]`
	switch {
	case chosen.err != nil:
		return blocked(HostOpencode, chosen.path,
			fmt.Sprintf("%v; add this yourself: %s", chosen.err, line))
	case chosen.held.isLocked():
		return blocked(HostOpencode, chosen.path, "read-only; add this yourself: "+line)
	default:
		return Step{Host: HostOpencode, Path: chosen.path, Action: ActionWrite, entry: own}
	}
}

func (read reader) unwiring(configs []config, own string) []Step {
	var steps []Step
	for _, one := range configs {
		if one.err != nil {
			steps = append(steps, blocked(HostOpencode, one.path,
				fmt.Sprintf("%v; remove %q from its instructions yourself", one.err, own)))
		}
		for index, entry := range one.entries {
			if read.expand(entry) != own || slices.Contains(one.entries[:index], entry) {
				continue
			}
			if one.held.isLocked() {
				steps = append(steps, blocked(HostOpencode, one.path,
					fmt.Sprintf("read-only; remove %q from its instructions yourself", entry)))
				continue
			}
			steps = append(steps, Step{
				Host: HostOpencode, Path: one.path, Action: ActionRemove, entry: entry,
			})
		}
	}
	return steps
}

func (read reader) opencodeMemory(homes Homes, entries []string) []source {
	global := filepath.Join(homes.Opencode, "AGENTS.md")
	found := read.sources(global)
	if len(found) == 0 {
		found = read.sources(filepath.Join(homes.User, ".claude", "CLAUDE.md"))
	}
	for _, entry := range entries {
		// A relative entry is looked for in each project, not at user level.
		if pattern := read.expand(entry); filepath.IsAbs(pattern) {
			matches, _ := filepath.Glob(pattern)
			found = append(found, read.sources(matches...)...)
		}
	}
	return found
}

func applyConfig(step Step) error {
	held, err := inspect(step.Path)
	if err != nil {
		return err
	}
	if step.Action == ActionWrite {
		edited, addErr := jsondoc.AddListEntry(held.content, instructionsKey, step.entry)
		if addErr != nil {
			return fmt.Errorf("edit %q: %w", step.Path, addErr)
		}
		return writeThrough(step.Path, edited, held.mode)
	}
	created, err := jsondoc.AddListEntry(nil, instructionsKey, step.entry)
	if err != nil {
		return fmt.Errorf("edit %q: %w", step.Path, err)
	}
	// A file holding just what we would create is ours to delete.
	if bytes.Equal(held.content, created) && !held.isLink {
		if err = os.Remove(step.Path); err != nil {
			return fmt.Errorf("remove %q: %w", step.Path, err)
		}
		return nil
	}
	edited, _, err := jsondoc.RemoveListEntry(held.content, instructionsKey, step.entry)
	if err != nil {
		return fmt.Errorf("edit %q: %w", step.Path, err)
	}
	return writeThrough(step.Path, edited, held.mode)
}
