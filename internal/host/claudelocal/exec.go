package claudelocal

import (
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

type Claude interface {
	Add(project, name string, entry Entry) error
	Remove(project, name string) error
}

type Exec struct{}

var _ Claude = Exec{}

func Installed() bool {
	_, err := exec.LookPath("claude")
	return err == nil
}

func (Exec) Add(project, name string, entry Entry) error {
	body, err := json.Marshal(struct {
		Type string `json:"type"`
		Entry
	}{Type: "stdio", Entry: entry})
	if err != nil {
		return fmt.Errorf("marshal %s: %w", name, err)
	}
	return run(project, "add-json", "--scope", "local", "--", name, string(body))
}

func (Exec) Remove(project, name string) error {
	return run(project, "remove", "--scope", "local", "--", name)
}

func run(project, verb string, rest ...string) error {
	// Fixed binary and verbs; the working directory selects the project Claude keys by.
	//nolint:gosec // see above.
	cmd := exec.CommandContext(
		context.Background(), "claude", append([]string{"mcp", verb}, rest...)...,
	)
	cmd.Dir = project
	out, err := cmd.CombinedOutput()
	if err != nil {
		line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
		return fmt.Errorf("claude mcp %s: %w: %s", verb, err, line)
	}
	return nil
}
