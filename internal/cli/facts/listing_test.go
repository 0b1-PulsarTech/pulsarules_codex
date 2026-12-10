package facts

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
)

func TestCommand_Run_ReportsListingBytes(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	skill := "---\nname: go-style\ndescription: Go naming\n---\n# body that never reaches the listing\n"
	hidden := "---\nname: niche\ndescription: Rarely used\ndisable-model-invocation: true\n---\n"
	agent := "---\nname: planner\ndescription: Plans work\ntools: Read\n---\nbody\n"
	rule := "---\ndescription: Cursor text\nglobs:\nalwaysApply: false\n---\nbody\n"
	writeFile(t, filepath.Join(root, ".claude/skills/go-style/SKILL.md"), skill)
	writeFile(t, filepath.Join(root, ".claude/skills/niche/SKILL.md"), hidden)
	writeFile(t, filepath.Join(root, ".claude/agents/planner.md"), agent)
	writeFile(t, filepath.Join(root, ".claude/agents/quiet.md"), hidden)
	writeFile(t, filepath.Join(root, ".cursor/agents/planner.md"), agent)
	writeFile(t, filepath.Join(root, ".cursor/rules/go-style.mdc"), rule)
	load := func(string) (*projectfile.File, error) { return &projectfile.File{}, nil }

	var out bytes.Buffer
	cmd := boundCommand(t, "--project", root)
	if err := cmd.Run(&out, Collaborators{LoadFile: load}); err != nil {
		t.Fatalf("Run() = %v", err)
	}

	for _, want := range []string{
		"listing: .claude/skills 1 entries 17 bytes (1 hidden)\n",
		"listing: .claude/agents 2 entries 33 bytes\n",
		"listing: .cursor/agents 1 entries 17 bytes\n",
		"listing: .cursor/rules 1 entries 19 bytes\n",
		"project-listing: 86 bytes\n",
	} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}
