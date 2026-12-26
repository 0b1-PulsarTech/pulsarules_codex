package skillgate

import (
	"os"
	"path/filepath"
	"testing"
)

func writeAgent(t *testing.T, root, name, frontmatter string) {
	t.Helper()
	dir := filepath.Join(root, ".claude", "agents")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	body := "---\nname: " + name + "\n" + frontmatter + "---\nYou review code.\n"
	if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestAgents_HasSkillTool(t *testing.T) {
	t.Parallel()

	project, home := t.TempDir(), t.TempDir()
	writeAgent(t, project, "reader", "tools: Read, Grep, Edit\n")
	writeAgent(t, project, "loader", "tools:\n  - Read\n  - Skill\n")
	writeAgent(t, project, "inherits", "model: sonnet\n")
	writeAgent(t, project, "barred", "disallowedTools: Skill, WebFetch\n")
	writeAgent(t, home, "homely", "tools: Skill, Write\n")
	writeAgent(t, project, "broken", "tools: [Read\n")
	agents := Agents{ProjectDir: project, Home: home}
	testCases := []struct {
		name      string
		agentID   string
		agentType string
		want      bool
	}{
		{name: "the main agent has it", want: true},
		{name: "a tools list without Skill", agentID: "a1", agentType: "reader"},
		{name: "a tools list with Skill", agentID: "a1", agentType: "loader", want: true},
		{
			name:      "no tools key inherits every tool",
			agentID:   "a1",
			agentType: "inherits",
			want:      true,
		},
		{name: "Skill disallowed", agentID: "a1", agentType: "barred"},
		{name: "a user-level agent", agentID: "a1", agentType: "homely", want: true},
		{name: "unreadable frontmatter fails open", agentID: "a1", agentType: "broken"},
		{name: "built-in general-purpose", agentID: "a1", agentType: "general-purpose", want: true},
		{name: "an unknown type fails open", agentID: "a1", agentType: "acme-plugin:helper"},
		{name: "a path in the type", agentID: "a1", agentType: "../reader"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := agents.HasSkillTool(testCase.agentID, testCase.agentType)
			if got != testCase.want {
				t.Fatalf("HasSkillTool(%q, %q) = %v, want %v",
					testCase.agentID, testCase.agentType, got, testCase.want)
			}
		})
	}
}

func TestGate_Needed_AgentPreloadedSkill(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	writeAgent(t, project, "implementer", "skills:\n    - integration-tests\n    - go-style\n")
	writeAgent(t, project, "plugin", "skills: acme:integration-tests\n")
	writeAgent(t, project, "plain", "model: sonnet\n")
	gate := embeddedGate(t)
	gate.Agents.ProjectDir = project
	testCases := []struct {
		name      string
		agentType string
		wantDeny  bool
	}{
		{name: "the frontmatter preloads the skill", agentType: "implementer"},
		{name: "a plugin-qualified preload", agentType: "plugin"},
		{name: "no preload still needs it", agentType: "plain", wantDeny: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			call := Call{
				Session: "s1", AgentID: "a-" + testCase.agentType, AgentType: testCase.agentType,
				Tool: "Edit", ProjectDir: project, CWD: project,
				FilePath: filepath.Join(project, "pkg", "a_test.go"),
			}
			need, denied := gate.Needed(call)
			if denied != testCase.wantDeny {
				t.Fatalf("Needed() = %+v, %v, want deny %v", need, denied, testCase.wantDeny)
			}
		})
	}
}

func TestAgents_IsReadOnly(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	writeAgent(t, project, "barred", "disallowedTools: Agent, Write, Edit\n")
	writeAgent(t, project, "reader", "tools: Read, Bash\n")
	writeAgent(t, project, "writer", "tools: Read, Edit\n")
	writeAgent(t, project, "creator", "tools: Read, Write\n")
	writeAgent(t, project, "wildcard", "tools: \"*\"\n")
	writeAgent(t, project, "inherits", "model: sonnet\n")
	writeAgent(t, project, "broken", "tools: [Read\n")
	agents := Agents{ProjectDir: project}
	testCases := []struct {
		name      string
		agentID   string
		agentType string
		want      bool
	}{
		{name: "the main agent", agentType: "barred"},
		{name: "Edit disallowed", agentID: "a1", agentType: "barred", want: true},
		{name: "a tools list without Edit", agentID: "a1", agentType: "reader", want: true},
		{name: "a tools list with Edit", agentID: "a1", agentType: "writer"},
		{name: "a tools list with Write", agentID: "a1", agentType: "creator"},
		{name: "a tools list with every tool", agentID: "a1", agentType: "wildcard"},
		{name: "every tool inherited", agentID: "a1", agentType: "inherits"},
		{name: "unreadable frontmatter", agentID: "a1", agentType: "broken"},
		{name: "built-in Explore", agentID: "a1", agentType: "Explore", want: true},
		{name: "built-in Plan", agentID: "a1", agentType: "Plan", want: true},
		{name: "an unknown type", agentID: "a1", agentType: "acme-plugin:helper"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := agents.IsReadOnly(testCase.agentID, testCase.agentType)
			if got != testCase.want {
				t.Fatalf("IsReadOnly(%q, %q) = %v, want %v",
					testCase.agentID, testCase.agentType, got, testCase.want)
			}
		})
	}
}

func TestAgents_PinsModel(t *testing.T) {
	t.Parallel()

	project := t.TempDir()
	writeAgent(t, project, "pinned", "model: sonnet\n")
	writeAgent(t, project, "inherits", "model: inherit\n")
	writeAgent(t, project, "unset", "tools: Read\n")
	agents := Agents{ProjectDir: project}
	testCases := []struct {
		agentType string
		want      bool
	}{
		{"pinned", true},
		{"inherits", false},
		{"unset", false},
		{"general-purpose", false},
		{"", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.agentType, func(t *testing.T) {
			t.Parallel()
			if got := agents.PinsModel(testCase.agentType); got != testCase.want {
				t.Fatalf("PinsModel(%q) = %v, want %v", testCase.agentType, got, testCase.want)
			}
		})
	}
}
