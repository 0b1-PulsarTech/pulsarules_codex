package mcp

import (
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/blackwell-systems/agent-lsp/skills"
	"gopkg.in/yaml.v3"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

type skillFrontmatter struct {
	AllowedTools any `yaml:"allowed-tools"`
}

func frontmatterTools(tb testing.TB, name string) []string {
	tb.Helper()
	raw, err := fs.ReadFile(skills.Files, name+"/SKILL.md")
	if err != nil {
		tb.Fatalf("read %s: %v", name, err)
	}
	rest, _ := strings.CutPrefix(string(raw), "---\n")
	front, _, _ := strings.Cut(rest, "\n---\n")
	var parsed skillFrontmatter
	if err = yaml.Unmarshal([]byte(front), &parsed); err != nil {
		tb.Fatalf("frontmatter of %s: %v", name, err)
	}
	var tools []string
	switch value := parsed.AllowedTools.(type) {
	case string:
		tools = strings.Fields(value)
	case []any:
		for _, item := range value {
			tools = append(tools, strings.TrimSpace(fmt.Sprint(item)))
		}
	}
	for pos, tool := range tools {
		tools[pos] = strings.TrimPrefix(tool, "mcp__"+mcpserver.AgentLSP+"__")
	}
	return tools
}

func TestAllowedSkillsExistUpstream(t *testing.T) {
	t.Parallel()

	allowed := allowedSkills()
	if len(allowed) != 10 {
		t.Errorf("allowlist has %d skills, want 10", len(allowed))
	}
	for _, name := range allowed {
		if !slices.Contains(skills.Names(), name) {
			t.Errorf("allowlisted %q is not an upstream skill", name)
		}
	}
}

func TestRequiredToolsAgreeWithFrontmatter(t *testing.T) {
	t.Parallel()

	denied := mcpserver.CapabilityFor(mcpserver.AgentLSP, language.TypeScript).Deny
	skipped := PlanVendored(detect.NewSet(language.TypeScript)).Skipped
	for _, name := range allowedSkills() {
		listed := frontmatterTools(t, name)
		needsDenied := slices.ContainsFunc(listed, func(tool string) bool {
			return slices.Contains(denied, tool)
		})
		if got := slices.Contains(skipped, name); got != needsDenied {
			t.Errorf("%s: skipped = %v, but frontmatter tools %v name a denied tool = %v",
				name, got, listed, needsDenied)
		}
	}
}
