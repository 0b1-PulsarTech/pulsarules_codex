package mcpserver

import (
	"cmp"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Route struct {
	Server  string
	Backing Backing
}

type Backing struct {
	Pin  Pinned
	Args []string
}

func (backing Backing) arg(id language.ID) string {
	parts := append([]string{backing.Pin.Binary}, backing.Args...)
	return string(id) + ":" + strings.Join(parts, ",")
}

func languageLabel(id language.ID) string {
	labels := map[language.ID]string{
		language.Python: "Python", language.TypeScript: "TypeScript",
		language.JavaScript: "JavaScript", language.Rust: "Rust", language.Svelte: "Svelte",
	}
	return cmp.Or(labels[id], string(id))
}

func routes() map[language.ID]Route {
	tsServer := Backing{
		Pin: Pinned{
			Binary:  "tsgo",
			Version: "v0.0.0-20260820064610-89d5d5b2849a",
			Floor:   "v0.0.0-20260820064610-89d5d5b2849a",
			Probe:   ProbeBuildInfo,
			Install: "go install github.com/microsoft/typescript-go/cmd/tsgo@{version}",
		},
		Args: []string{"--lsp", "--stdio"},
	}
	return map[language.ID]Route{
		language.Go:   {Server: "gopls"},
		language.Dart: {Server: "dart"},
		language.Python: {Server: "agent-lsp", Backing: Backing{
			Pin: Pinned{
				Binary: "ty", Version: "0.0.84", Probe: ProbeVersionFlag,
				Install: "uv tool install ty@{version}",
			},
			Args: []string{"server"},
		}},
		language.Svelte:     {Server: "agent-lsp", Backing: svelteBacking("")},
		language.TypeScript: {Server: "agent-lsp", Backing: tsServer},
		language.JavaScript: {Server: "agent-lsp", Backing: tsServer},
		language.Rust: {Server: "agent-lsp", Backing: Backing{
			Pin: Pinned{Binary: "rust-analyzer", Install: "rustup component add rust-analyzer"},
		}},
	}
}
