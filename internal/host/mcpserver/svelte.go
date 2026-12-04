package mcpserver

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	RuntimeNode = "node"
	RuntimeBun  = "bun"

	svelteServer  = "svelte"
	svelteInstall = "rebuild localhost/svelte-tools and update its VERSIONS file"
)

func svelteBacking(runtime string) Backing {
	binary := "svelte-ls"
	if runtime == RuntimeBun {
		binary = "svelte-ls-bun"
	}
	return Backing{
		Pin: Pinned{
			Binary: binary, Version: "0.18.8", Probe: ProbeVersionsFile,
			Key: "svelte-language-server", Install: svelteInstall,
		},
		Args: []string{"--stdio"},
	}
}

func svelteDocs() Server {
	return Server{
		Name: svelteServer, Command: "svelte-mcp", AlwaysLoad: true,
		Pin: Pinned{
			Binary: "svelte-mcp", Version: "0.1.31", Probe: ProbeVersionsFile,
			Key: "@sveltejs/mcp", Install: svelteInstall,
		},
	}
}

func companions() map[language.ID][]string {
	return map[language.ID][]string{language.Svelte: {svelteServer}}
}

func backingFor(id language.ID, settings Settings) Backing {
	if id == language.Svelte {
		return svelteBacking(settings[svelteServer].Runtime)
	}
	return routes()[id].Backing
}

func runtimeWarnings(settings Settings) []string {
	switch runtime := settings[svelteServer].Runtime; runtime {
	case "", RuntimeNode, RuntimeBun:
		return nil
	default:
		return []string{
			"mcp.servers.svelte.runtime " + runtime + " is neither node nor bun; using node",
		}
	}
}

func imageWarnings(languages []language.ID) []string {
	const inspectTimeout = 5 * time.Second
	if !slices.Contains(languages, language.Svelte) {
		return nil
	}
	image, recorded := versionOf("image"), versionOf("image_id")
	podman, err := exec.LookPath("podman")
	if image == "" || recorded == "" || err != nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), inspectTimeout)
	defer cancel()
	//nolint:gosec // G204: the binary is podman and the image name comes from the VERSIONS file.
	out, err := exec.CommandContext(
		ctx, podman, "image", "inspect", "--format", "{{.Id}}", image,
	).Output()
	actual := strings.TrimSpace(string(out))
	if err != nil || actual == "" || actual == recorded {
		return nil
	}
	return []string{
		"svelte-tools image_id " + actual + " differs from " + recorded +
			" in the VERSIONS file (update: " + svelteInstall + ")",
	}
}

func versionsPath() string {
	dataHome := os.Getenv("XDG_DATA_HOME")
	if dataHome == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "svelte-tools", "VERSIONS")
}

func versionOf(key string) string {
	path := versionsPath()
	if path == "" {
		return ""
	}
	raw, err := os.ReadFile(path) //nolint:gosec // G304: the XDG data home plus a constant.
	if err != nil {
		return ""
	}
	for line := range strings.Lines(string(raw)) {
		name, value, found := strings.Cut(strings.TrimSpace(line), "=")
		if found && !strings.HasPrefix(name, "#") && strings.TrimSpace(name) == key {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
