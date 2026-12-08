package subagent

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func frontmatterOf(t *testing.T, doc string) map[string]any {
	t.Helper()

	rest, ok := strings.CutPrefix(doc, "---\n")
	head, _, found := strings.Cut(rest, "\n---\n")
	if !ok || !found {
		t.Fatalf("no frontmatter in:\n%s", doc)
	}
	var front map[string]any
	if err := yaml.Unmarshal([]byte(head), &front); err != nil {
		t.Fatalf("frontmatter is not YAML: %v\n%s", err, head)
	}
	return front
}

func TestRenderClaude_DescriptionSurvivesYAML(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("word ", 70) + "end"
	testCases := []struct {
		name        string
		description string
	}{
		{"colon", "Reviews: correctness and style"},
		{"double quote", `Says "hello" to the team`},
		{"single quote", "Don't touch it"},
		{"yaml keyword", "true"},
		{"hash and dash", "- first # second"},
		{"long line", long},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[1].agent
			agent.Description = testCase.description
			file, err := renderClaude(agent, "body", nil)
			if err != nil {
				t.Fatalf("renderClaude: %v", err)
			}
			front := frontmatterOf(t, string(file.Body))
			if front["description"] != testCase.description {
				t.Errorf("description = %q, want %q", front["description"], testCase.description)
			}
			if front["name"] != "implementer" || front["model"] != "sonnet" {
				t.Errorf("front = %v", front)
			}
		})
	}
}

func TestRenderClaude_Fields(t *testing.T) {
	t.Parallel()

	reviewer := fixtureAgents()[0].agent
	file, err := renderClaude(reviewer, "body text", nil)
	if err != nil {
		t.Fatalf("renderClaude: %v", err)
	}
	front := frontmatterOf(t, string(file.Body))
	if front["disallowedTools"] != "Agent, Write, Edit, NotebookEdit, WebFetch, WebSearch" {
		t.Errorf("disallowedTools = %v", front["disallowedTools"])
	}
	skills, _ := front["skills"].([]any)
	if len(skills) != 1 || skills[0] != "verification-before-done" {
		t.Errorf("skills = %v, want only the preloaded one", front["skills"])
	}
	want := "\n" + installedMarker() + "\n" + residualContract(reviewer.Access) + "\n\nbody text"
	if !strings.Contains(string(file.Body), want) {
		t.Errorf("marker, read-only sentence and body are not in order:\n%s", file.Body)
	}
	writer, err := renderClaude(fixtureAgents()[1].agent, "b", nil)
	if err != nil {
		t.Fatalf("renderClaude writer: %v", err)
	}
	if _, has := frontmatterOf(t, string(writer.Body))["skills"]; has {
		t.Error("skills key present without preload_skills")
	}
}

func TestRenderClaude_EffortByTier(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		index int
		want  any
	}{
		{"deep", 0, "high"},
		{"standard", 1, "medium"},
		{"fast has no effort key", 2, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			file, err := renderClaude(fixtureAgents()[testCase.index].agent, "body", nil)
			if err != nil {
				t.Fatalf("renderClaude: %v", err)
			}
			if got := frontmatterOf(t, string(file.Body))["effort"]; got != testCase.want {
				t.Errorf("effort = %v, want %v", got, testCase.want)
			}
		})
	}
}
