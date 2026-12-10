package install

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGoProject(tb testing.TB, dir, config string) {
	tb.Helper()

	files := map[string]string{
		"go.mod":  "module example.test/acme\n\ngo 1.24\n",
		"main.go": "package main\n\nfunc main() {}\n",
	}
	if config != "" {
		files[".pulsarules.yaml"] = config
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			tb.Fatal(err)
		}
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_LanguagesNonePrunesToTheNeutralSkills(t *testing.T) {
	projectDir := t.TempDir()
	writeGoProject(t, projectDir, "")
	base := Command{project: projectDir, all: true, noHooks: true, noMCP: true, noGitHooks: true}

	first := base
	first.languages = []string{"go"}
	if _, _, err := runCommand(t, &first); err != nil {
		t.Fatalf("first install: %v", err)
	}
	goStyle := []string{projectDir, ".claude", "skills", "go-style", "SKILL.md"}
	if !exists(t, goStyle...) {
		t.Fatal("go-style missing after the Go install")
	}

	second := base
	second.languages = []string{"none"}
	if _, _, err := runCommand(t, &second); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if exists(t, goStyle...) {
		t.Error("go-style survived --languages none")
	}
	if !exists(t, projectDir, ".claude", "skills", "commits", "SKILL.md") {
		t.Error("the neutral commits skill was pruned")
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_ExcludeThatEmptiesTheSetInstallsNeutralOnly(t *testing.T) {
	projectDir := t.TempDir()
	writeGoProject(t, projectDir, "version: 1\nexclude_languages: [go]\n")
	cmd := &Command{project: projectDir, all: true, noHooks: true, noMCP: true, noGitHooks: true}
	if _, _, err := runCommand(t, cmd); err != nil {
		t.Fatalf("install: %v", err)
	}
	if exists(t, projectDir, ".claude", "skills", "go-style", "SKILL.md") {
		t.Error("an emptied language set fell back to installing every skill")
	}
	if !exists(t, projectDir, ".claude", "skills", "commits", "SKILL.md") {
		t.Error("the neutral commits skill is missing")
	}
}
