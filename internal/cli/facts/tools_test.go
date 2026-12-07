package facts

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestCommand_Run_ListsTools(t *testing.T) {
	bin := t.TempDir()
	syscall.ForkLock.Lock()
	err := os.WriteFile(filepath.Join(bin, "ruff"), []byte("#!/bin/sh\n"), 0o700)
	syscall.ForkLock.Unlock()
	if err != nil {
		t.Fatalf("write stub: %v", err)
	}
	t.Setenv("PATH", bin)
	load := func(string) (*projectfile.File, error) {
		return &projectfile.File{Delegated: []projectfile.DelegatedEntry{
			{
				ID:     "svelte-check",
				Format: "svelte-check-machine-verbose",
				Run:    []string{"svelte-check"},
			},
		}}, nil
	}

	root := t.TempDir()
	for _, name := range []string{"main.go", "tool.py", "app.ts", "go.mod", "tsconfig.json", "pyproject.toml"} {
		writeFile(t, filepath.Join(root, name), "x\n")
	}
	var out bytes.Buffer
	cmd := boundCommand(t, "--project", root)
	if err = cmd.Run(&out, Collaborators{LoadFile: load}); err != nil {
		t.Fatalf("Run() = %v", err)
	}

	for _, want := range []string{
		"tool: ruff found at " + filepath.Join(bin, "ruff") + "\n",
		"tool: golangci-lint missing; analyzers without it: golangci-lint\n",
		"tool: tsgo missing; analyzers without it: tsgo\n",
		"tool: svelte-check missing; analyzers without it: svelte-check\n",
		"tool: gofumpt missing; analyzers without it: formatter-drift\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

func TestCommand_Run_ListsToolsWithoutProjectConfig(t *testing.T) {
	t.Parallel()

	load := func(string) (*projectfile.File, error) { return nil, nil }
	var out bytes.Buffer
	cmd := boundCommand(t, "--project", t.TempDir())
	if err := cmd.Run(&out, Collaborators{LoadFile: load}); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	if !strings.Contains(out.String(), "tool: golangci-lint ") {
		t.Errorf("output lacks the tools section:\n%s", out.String())
	}
}

func TestCommand_Run_ToolsWithoutTheirLanguageAreNotApplicable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "lib", "main.dart"), "void main() {}\n")
	writeFile(t, filepath.Join(root, "pubspec.yaml"), "name: acme\n")
	var out bytes.Buffer
	cmd := boundCommand(t, "--project", root)
	if err := cmd.Run(&out, Collaborators{LoadFile: noFile}); err != nil {
		t.Fatalf("Run() = %v", err)
	}
	for _, want := range []string{
		"tool: golangci-lint not applicable (no go files)\n",
		"tool: gofumpt not applicable (no go files)\n",
		"tool: ruff not applicable (no python files)\n",
		"tool: biome not applicable (no typescript, javascript or svelte files)\n",
		"tool: dart missing; analyzers without it: formatter-drift\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}
