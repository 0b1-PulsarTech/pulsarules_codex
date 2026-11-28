package subagent

import (
	"strings"
	"testing"

	"github.com/BurntSushi/toml"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type codexDoc struct {
	Name         string `toml:"name"`
	Description  string `toml:"description"`
	Effort       string `toml:"model_reasoning_effort"`
	Instructions string `toml:"developer_instructions"`
	Features     *struct {
		ShellTool *bool `toml:"shell_tool"`
	} `toml:"features"`
}

func decodeCodex(t *testing.T, file File) codexDoc {
	t.Helper()

	var doc codexDoc
	meta, err := toml.Decode(string(file.Body), &doc)
	if err != nil {
		t.Fatalf("not valid TOML: %v\n%s", err, file.Body)
	}
	if undecoded := meta.Undecoded(); len(undecoded) != 0 {
		t.Errorf("unexpected keys %v", undecoded)
	}
	return doc
}

func TestRenderCodex_Fields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		index      int
		wantEffort string
		wantLead   string
	}{
		{"deep read-only", 0, "high", "You are read-only"},
		{"standard writer", 1, "medium", "You may edit files only inside"},
		{"fast plan-file", 2, "low", "Write only the single plan file"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fixture := fixtureAgents()[testCase.index]
			file, err := renderCodex(fixture.agent, fixture.body)
			if err != nil {
				t.Fatalf("renderCodex: %v", err)
			}
			if file.Name != fixture.agent.ID+".toml" {
				t.Errorf("file name = %q", file.Name)
			}
			doc := decodeCodex(t, file)
			if doc.Name != fixture.agent.ID || doc.Description != fixture.agent.Description {
				t.Errorf("identity = %q / %q", doc.Name, doc.Description)
			}
			if doc.Effort != testCase.wantEffort {
				t.Errorf("effort = %q, want %q", doc.Effort, testCase.wantEffort)
			}
			if !strings.HasPrefix(doc.Instructions, testCase.wantLead) ||
				!strings.HasSuffix(doc.Instructions, fixture.body+"\n") {
				t.Errorf("instructions = %q", doc.Instructions)
			}
			if !strings.HasPrefix(string(file.Body), "# "+installedLine()) {
				t.Errorf("owned marker is not the first line:\n%s", file.Body)
			}
		})
	}
}

func TestRenderCodex_BodiesAndDescriptionsSurviveTOML(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		description string
		body        string
	}{
		{"triple single quotes", "d", "run ''' now\n\n## Return contract\n"},
		{"triple double quotes", "d", `say """ now` + "\n"},
		{"both", "d", "a ''' b \"\"\" c \\ d"},
		{"backslashes", "d", `path C:\x\y and \n`},
		{"trailing quote", "d", "it's"},
		{"control characters", "d", "a\x1bb\r\nc"},
		{"description colon", "Reviews: correctness", "b"},
		{"description quote", `Says "hi" \ there`, "b"},
		{"description triple quote", "a ''' b", "b"},
		{"description tab", "a\tb", "b"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[1].agent
			agent.Description = testCase.description
			file, err := renderCodex(agent, testCase.body)
			if err != nil {
				t.Fatalf("renderCodex: %v", err)
			}
			doc := decodeCodex(t, file)
			if doc.Description != testCase.description {
				t.Errorf("description = %q, want %q", doc.Description, testCase.description)
			}
			if !strings.HasSuffix(doc.Instructions, strings.TrimSpace(testCase.body)+"\n") {
				t.Errorf("body lost: %q", doc.Instructions)
			}
		})
	}
}

func TestRenderCodex_UnknownTier(t *testing.T) {
	t.Parallel()

	agent := fixtureAgents()[1].agent
	agent.Tier = knowledge.SubagentTier("huge")
	if _, err := renderCodex(agent, "b"); err == nil {
		t.Fatal("expected an error for an unknown tier")
	}
}

func TestRenderCodex_ShellDenyDisablesTheShellTool(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		deny []string
		want bool
	}{
		{"shell denied", []string{"shell"}, true},
		{"shell and web denied", []string{"web", "shell"}, true},
		{"web only stays prompt-only", []string{"web"}, false},
		{"nothing denied", nil, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[1].agent
			agent.DenyTools = testCase.deny
			file, err := renderCodex(agent, "body")
			if err != nil {
				t.Fatalf("renderCodex: %v", err)
			}
			doc := decodeCodex(t, file)
			if !testCase.want {
				if doc.Features != nil {
					t.Errorf("unexpected [features] table:\n%s", file.Body)
				}
				return
			}
			if doc.Features == nil || doc.Features.ShellTool == nil || *doc.Features.ShellTool {
				t.Errorf("features.shell_tool is not false:\n%s", file.Body)
			}
			if doc.Instructions == "" || doc.Name != agent.ID {
				t.Errorf("top-level keys lost behind the table: %+v", doc)
			}
		})
	}
}
