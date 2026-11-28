package render

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func subagentFixture(t *testing.T, agentDoc string) (*knowledge.Index, *Renderer) {
	t.Helper()

	const fixtureRule = "---\nid: honesty\nname: Honesty\n---\n\n> Be honest.\n\n" +
		`{{define "must"}}` + "\n1. Label every claim RUN or READ.\n{{end}}\n\n" +
		`{{define "examples"}}` + "\nExample text.\n{{end}}\n\n" +
		`{{define "forbidden"}}` + "\n- Claiming what you did not run.\n{{end}}\n"

	root := t.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	files := map[string]string{
		"skills.yaml":         "skills:\n  - id: project-router\n    name: R\n    description: d\n",
		"rules/honesty.md":    fixtureRule,
		"patterns/README.md":  "# p\n",
		"workflows/README.md": "# w\n",
		"subagents/agent.md":  agentDoc,
	}
	for name, content := range files {
		path := filepath.Join(standards, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatalf("write: %v", err)
		}
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	_, templates, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load embedded: %v", err)
	}
	rnd, err := NewRenderer(templates)
	if err != nil {
		t.Fatalf("NewRenderer: %v", err)
	}
	return idx, rnd
}

func agentDoc(extra string) string {
	return "---\nid: agent\nname: Agent\ndescription: Does work.\ntier: fast\naccess: read-only\n" +
		extra + "---\n\nDo the work.\n\n## Return contract\n\nReturn it.\n"
}

func TestRenderSubagent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		extra   string
		want    []string
		notWant []string
	}{
		{
			"plain body only",
			"",
			[]string{"Do the work.", "## Return contract"},
			[]string{"Standing rules", "Load these skills"},
		},
		{
			"default sections are must and forbidden",
			"compose_rules: [honesty]\n",
			[]string{
				"## Standing rules", "### Must", "#### Honesty", "RUN or READ",
				"### Forbidden", "Claiming what you did not run.",
			},
			[]string{"Example text."},
		},
		{
			"sections override",
			"compose_rules: [honesty]\nsections: [examples]\n",
			[]string{"### Examples", "Example text."},
			[]string{"RUN or READ", "### Forbidden"},
		},
		{
			"standing rules heading has one blank line",
			"compose_rules: [honesty]\n",
			[]string{"## Standing rules\n\n### Must"},
			nil,
		},
		{
			"skills are the envelope's business",
			"preload_skills: [project-router]\nload_skills: [project-router, other]\n",
			[]string{"Do the work."},
			[]string{"Load these skills"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			idx, rnd := subagentFixture(t, agentDoc(testCase.extra))
			agent, _ := idx.Subagent("agent")
			got, err := rnd.RenderSubagent(idx, agent)
			if err != nil {
				t.Fatalf("RenderSubagent: %v", err)
			}
			for _, want := range testCase.want {
				if !strings.Contains(got, want) {
					t.Errorf("missing %q in:\n%s", want, got)
				}
			}
			for _, notWant := range testCase.notWant {
				if strings.Contains(got, notWant) {
					t.Errorf("unexpected %q in:\n%s", notWant, got)
				}
			}
		})
	}
}

func TestRenderSubagent_UnknownComposition(t *testing.T) {
	t.Parallel()

	idx, rnd := subagentFixture(t, agentDoc(""))
	agent := knowledge.Subagent{ID: "agent", ComposeRules: []string{"nope"}}
	_, err := rnd.RenderSubagent(idx, agent)
	want := `unknown composition: subagent "agent" composes unknown rule "nope"`
	if !errors.Is(err, ErrUnknownComposition) || err.Error() != want {
		t.Fatalf("err = %v, want %q", err, want)
	}
}

func TestRenderSubagent_KeepsTemplateSyntaxInBody(t *testing.T) {
	t.Parallel()

	doc := strings.Replace(agentDoc(""), "Do the work.", "Print {{.Name}} as is.", 1)
	idx, rnd := subagentFixture(t, doc)
	agent, _ := idx.Subagent("agent")
	got, err := rnd.RenderSubagent(idx, agent)
	if err != nil {
		t.Fatalf("RenderSubagent: %v", err)
	}
	if !strings.Contains(got, "Print {{.Name}} as is.") {
		t.Errorf("template syntax in the body was interpreted:\n%s", got)
	}
}
