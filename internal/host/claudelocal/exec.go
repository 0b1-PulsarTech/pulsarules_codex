package claudelocal

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Claude interface {
	Add(project, name string, entry Entry) error
	Remove(project, name string) error
}

type Exec struct {
	Path      string
	Home      string
	ConfigDir string
}

var _ Claude = Exec{}

func (client Exec) Add(project, name string, entry Entry) error {
	entry.Type = entry.kind()
	body, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("marshal %s: %w", name, err)
	}
	return client.run(project, "add-json", "--scope", "local", "--", name, string(body))
}

func (client Exec) Remove(project, name string) error {
	return client.run(project, "remove", "--scope", "local", "--", name)
}

func (client Exec) run(project, verb string, rest ...string) error {
	// Fixed binary and verbs; the working directory selects the project Claude keys by.
	//nolint:gosec // see above.
	cmd := exec.CommandContext(
		context.Background(), client.Path, append([]string{"mcp", verb}, rest...)...,
	)
	cmd.Dir = project
	// The same locations the installer resolved, so a redirected home is never bypassed.
	cmd.Env = os.Environ()
	if client.Home != "" {
		cmd.Env = append(cmd.Env, "HOME="+client.Home)
	}
	if client.ConfigDir != "" {
		cmd.Env = append(cmd.Env, "CLAUDE_CONFIG_DIR="+client.ConfigDir)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return fmt.Errorf("claude mcp %s: %w: %s", verb, err, line)
	}
	return nil
}
