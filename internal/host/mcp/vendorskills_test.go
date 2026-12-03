package mcp

import (
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func diagnosticsSkills() []string {
	return []string{"lsp-rename", "lsp-safe-edit", "lsp-verify"}
}

func TestPlanVendored(t *testing.T) {
	t.Parallel()

	const total = 10
	testCases := []struct {
		name        string
		languages   detect.Set
		wantInstall int
		wantSkipped []string
	}{
		{"go only", detect.NewSet(language.Go), 0, nil},
		{"no language", detect.NewSet(), 0, nil},
		{"python", detect.NewSet(language.Python), total, nil},
		{"typescript only", detect.NewSet(language.TypeScript), total - 3, diagnosticsSkills()},
		{"python and typescript", detect.NewSet(language.Python, language.TypeScript), total, nil},
		{
			"go and typescript", detect.NewSet(language.Go, language.TypeScript), total - 3,
			diagnosticsSkills(),
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := PlanVendored(testCase.languages)
			if len(got.Install) != testCase.wantInstall {
				t.Errorf("installed %d skills, want %d", len(got.Install), testCase.wantInstall)
			}
			if !slices.Equal(got.Skipped, testCase.wantSkipped) {
				t.Errorf("skipped = %v, want %v", got.Skipped, testCase.wantSkipped)
			}
		})
	}
}

func TestVendoredPinMatchesCatalogue(t *testing.T) {
	t.Parallel()

	binary, ok := debug.ReadBuildInfo()
	if !ok {
		t.Fatal("no build info in the test binary")
	}
	server, found := mcpserver.ServerFor(language.Python)
	if !found {
		t.Fatal("python has no server")
	}
	var version string
	for _, dep := range binary.Deps {
		if dep.Path == "github.com/blackwell-systems/agent-lsp" {
			version = dep.Version
		}
	}
	if version == "" || version != server.Pin.Version {
		t.Errorf("go.mod agent-lsp = %q, catalogue pin = %q", version, server.Pin.Version)
	}
}

func TestNavigationLanguagesFollowTable(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	var got []string
	for _, skill := range idx.Generated {
		if skill.ID == "agent-lsp-navigation" {
			got = slices.Sorted(slices.Values(skill.Languages))
		}
	}
	served := mcpserver.LanguagesServedBy(mcpserver.AgentLSP)
	want := make([]string, len(served))
	for pos, id := range served {
		want[pos] = string(id)
	}
	if len(got) == 0 || !slices.Equal(got, want) {
		t.Errorf("agent-lsp-navigation languages = %v, table serves %v", got, want)
	}
}

func TestWriteVendored(t *testing.T) {
	t.Parallel()

	skillsDir := t.TempDir()
	names := []string{"lsp-explore", "lsp-verify"}
	for range 2 {
		backedUp, err := WriteVendored(skillsDir, names, gitignore.ModeGitignore)
		if err != nil {
			t.Fatalf("WriteVendored: %v", err)
		}
		if len(backedUp) != 0 {
			t.Errorf("backed up %v, want none: files must carry the owned marker", backedUp)
		}
	}
	for _, path := range []string{
		filepath.Join("lsp-verify", "SKILL.md"),
		filepath.Join("lsp-explore", "references", "patterns.md"),
	} {
		raw, err := os.ReadFile(filepath.Join(skillsDir, path)) //nolint:gosec // temp dir.
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		if !strings.Contains(string(raw), ownedfile.Marker) {
			t.Errorf("%s lacks the owned marker", path)
		}
	}
	raw, err := os.ReadFile( //nolint:gosec // temp dir.
		filepath.Join(skillsDir, "lsp-verify", "SKILL.md"),
	)
	if err != nil {
		t.Fatalf("read skill: %v", err)
	}
	if !strings.HasPrefix(string(raw), "---\nname: lsp-verify\n") ||
		!strings.Contains(string(raw), "license: MIT") {
		t.Errorf("frontmatter or license line lost: %.120q", raw)
	}
}
