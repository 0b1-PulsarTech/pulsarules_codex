package install

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
)

func runCommand(tb testing.TB, cmd *Command) (stdout, stderr string, err error) {
	tb.Helper()

	wired := testWiring(tb)
	stdout, stderr = captureStreams(tb, func() { err = wired.run(cmd) })
	return stdout, stderr, err
}

func exists(tb testing.TB, parts ...string) bool {
	tb.Helper()

	_, err := os.Stat(filepath.Join(parts...))
	return err == nil
}

func listDir(tb testing.TB, dir string) []string {
	tb.Helper()

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_ComponentsInstallOnlyTheListedParts(t *testing.T) {
	stubGoplsSoClaudeMCPIsWired(t)

	testCases := []struct {
		name       string
		components []string
		skills     []string
		wantFiles  []string
		wantAbsent []string
	}{
		{
			name:       "hooks only",
			components: []string{"hooks"},
			wantFiles:  []string{".claude/settings.json"},
			wantAbsent: []string{".claude/skills", ".mcp.json", ".claude/agents"},
		},
		{
			name:       "mcp only",
			components: []string{"mcp"},
			wantFiles:  []string{".mcp.json"},
			wantAbsent: []string{".claude/settings.json", ".claude/skills/commits"},
		},
		{
			name:       "skills only",
			components: []string{"skills"},
			skills:     []string{"commits"},
			wantFiles:  []string{".claude/skills/commits/SKILL.md"},
			wantAbsent: []string{".claude/settings.json", ".mcp.json", ".claude/agents"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			projectDir := t.TempDir()
			cmd := &Command{
				project: projectDir, components: testCase.components, skills: testCase.skills,
				languages: []string{"go"}, noGitHooks: true,
			}
			if _, _, err := runCommand(t, cmd); err != nil {
				t.Fatalf("install: %v", err)
			}
			for _, rel := range testCase.wantFiles {
				if !exists(t, projectDir, rel) {
					t.Errorf("%s is missing", rel)
				}
			}
			for _, rel := range testCase.wantAbsent {
				if exists(t, projectDir, rel) {
					t.Errorf("%s was written", rel)
				}
			}
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_SubagentsOnlyLeavesTheSkillTreeAlone(t *testing.T) {
	projectDir := t.TempDir()
	first := &Command{
		project: projectDir, skills: []string{"commits", "verification-before-done"},
		languages: []string{"go"}, noHooks: true, noMCP: true, noGitHooks: true, noSubagents: true,
	}
	if _, _, err := runCommand(t, first); err != nil {
		t.Fatalf("first install: %v", err)
	}
	skills := filepath.Join(projectDir, ".claude", "skills")
	before := listDir(t, skills)

	second := &Command{
		project: projectDir, components: []string{"subagents"}, languages: []string{"go"},
		noGitHooks: true,
	}
	if _, _, err := runCommand(t, second); err != nil {
		t.Fatalf("second install: %v", err)
	}
	if after := listDir(t, skills); !slices.Equal(before, after) {
		t.Errorf("skills changed from %v to %v", before, after)
	}
	if !exists(t, projectDir, ".claude", "agents", "implementer.md") {
		t.Errorf(
			"implementer agent missing: %v",
			listDir(t, filepath.Join(projectDir, ".claude", "agents")),
		)
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_ComponentsErrors(t *testing.T) {
	testCases := []struct {
		name string
		cmd  Command
	}{
		{name: "unknown part", cmd: Command{components: []string{"bogus"}}},
		{
			name: "skill flags without the skills part",
			cmd:  Command{components: []string{"hooks"}, skills: []string{"commits"}},
		},
		{
			name: "all without the skills part",
			cmd:  Command{components: []string{"hooks"}, all: true},
		},
		{
			name: "subagent ids without the subagents part",
			cmd:  Command{components: []string{"hooks"}, subagents: []string{"implementer"}},
		},
		{
			name: "a listed part also dropped",
			cmd:  Command{components: []string{"hooks"}, noHooks: true},
		},
		{
			name: "an empty list",
			cmd:  Command{componentsGiven: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			projectDir := t.TempDir()
			cmd := testCase.cmd
			cmd.project, cmd.languages = projectDir, []string{"go"}
			_, _, err := runCommand(t, &cmd)
			if !errors.Is(err, command.ErrUsage) {
				t.Fatalf("error = %v, want a usage error", err)
			}
			if exists(t, projectDir, ".claude") {
				t.Error("a rejected install still wrote .claude")
			}
		})
	}
}

//nolint:paralleltest // captureStreams swaps os.Stdout and os.Stderr.
func TestRun_DependencyWarnings(t *testing.T) {
	testCases := []struct {
		name string
		cmd  Command
		want []string
	}{
		{
			name: "hooks without the router",
			cmd:  Command{components: []string{"hooks"}},
			want: []string{"hooks need skill project-router, which is not installed"},
		},
		{
			name: "a mention left out of an explicit list",
			cmd: Command{
				skills: []string{"l10n"}, noHooks: true, noMCP: true,
				noSubagents: true,
			},
			want: []string{"skill l10n mentions l10n-svelte"},
		},
		{
			name: "an explicit subagent pulls its preloads",
			cmd: Command{
				skills: []string{"commits"}, subagents: []string{"implementer"}, noHooks: true,
				noMCP: true,
			},
			want: []string{"pulled in by dependency: verification-before-done"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			cmd := testCase.cmd
			cmd.project, cmd.languages, cmd.noGitHooks = t.TempDir(), []string{"go"}, true
			stdout, stderr, err := runCommand(t, &cmd)
			if err != nil {
				t.Fatalf("install: %v", err)
			}
			for _, want := range testCase.want {
				if !strings.Contains(stdout+stderr, want) {
					t.Errorf("output lacks %q:\nstdout=%s\nstderr=%s", want, stdout, stderr)
				}
			}
		})
	}
}
