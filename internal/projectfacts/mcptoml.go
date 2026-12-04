package projectfacts

import (
	"os"

	"github.com/BurntSushi/toml"
)

type tomlDoc struct {
	Servers map[string]toml.Primitive `toml:"mcp_servers"`
}

func addTOML(servers Servers, file string) {
	// A missing or malformed file means "not configured": every reader is advisory.
	raw, err := os.ReadFile(file) //nolint:gosec // the caller names the host's own config dir.
	if err != nil {
		return
	}
	var doc tomlDoc
	meta, err := toml.Decode(string(raw), &doc)
	if err != nil {
		return
	}
	for name, prim := range doc.Servers {
		var entry struct {
			Command string   `toml:"command"`
			Args    []string `toml:"args"`
		}
		if meta.PrimitiveDecode(prim, &entry) != nil {
			continue
		}
		servers.add(Server{Name: name, Command: entry.Command, Args: entry.Args, Host: HostCodex})
	}
}
