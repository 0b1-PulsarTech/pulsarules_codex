package mcpconfig

import (
	"fmt"
	"io"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/loader"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/registry"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

func Load(base, userConfigDir string, warn io.Writer) projectfile.MCPEntry {
	rules := registry.ConfigRules()
	file, err := loader.New(rules, userConfigDir).Load(base, "", "")
	if err != nil && userConfigDir != "" {
		// A bad user layer must not switch off the project's opt-in, so retry without it.
		bare, retryErr := loader.New(rules, "").Load(base, "", "")
		if retryErr == nil {
			_, _ = fmt.Fprintf(warn, "ignoring user config for the tracker opt-in: %s\n",
				printable.Line(err.Error()))
			return entryOf(bare)
		}
	}
	// A broken project file means no opt-in; governance reports the file itself.
	if err != nil {
		return projectfile.MCPEntry{}
	}
	return entryOf(file)
}

func entryOf(file *projectfile.File) projectfile.MCPEntry {
	if file == nil {
		return projectfile.MCPEntry{}
	}
	return file.MCP
}
