package subagent

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type fixtureAgent struct {
	agent knowledge.Subagent
	body  string
}

func fixtureAgents() []fixtureAgent {
	return []fixtureAgent{
		{
			agent: knowledge.Subagent{
				ID: "reviewer", Name: "Reviewer",
				Description:   "Reviews a change: runs it and reports findings.",
				Tier:          knowledge.TierDeep,
				Access:        knowledge.AccessReadOnly,
				DenyTools:     []string{"web"},
				PreloadSkills: []string{"verification-before-done"},
				LoadSkills:    []string{"project-router"},
			},
			body: "Review the diff.\n\n## Return contract\n\nReturn the findings.",
		},
		{
			agent: knowledge.Subagent{
				ID: "implementer", Name: "Implementer",
				Description: "Implements one bounded slice.",
				Tier:        knowledge.TierStandard,
				Access:      knowledge.AccessWriter,
			},
			body: "Implement the slice.\n\n## Return contract\n\nReturn the commits.",
		},
		{
			agent: knowledge.Subagent{
				ID: "planner", Name: "Planner",
				Description: "Writes a plan file.",
				Tier:        knowledge.TierFast,
				Access:      knowledge.AccessPlanFile,
				DenyTools:   []string{"shell", "web"},
			},
			body: "Write the plan.\n\n## Return contract\n\nReturn the plan path.",
		},
	}
}

func assertGolden(t *testing.T, host Host, name string, got []byte) {
	t.Helper()

	path := filepath.Join("testdata", string(host), name+".golden")
	if os.Getenv("UPDATE_GOLDEN") != "" {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			t.Fatalf("write golden: %v", err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("%s differs from golden:\n--- got\n%s\n--- want\n%s", path, got, want)
	}
}

func TestRender_Goldens(t *testing.T) {
	t.Parallel()

	for _, host := range Hosts() {
		for _, fixture := range fixtureAgents() {
			t.Run(string(host)+"/"+fixture.agent.ID, func(t *testing.T) {
				t.Parallel()
				file, err := Render(host, fixture.agent, fixture.body)
				if err != nil {
					t.Fatalf("Render: %v", err)
				}
				if !strings.HasPrefix(file.Name, fixture.agent.ID+".") {
					t.Errorf("file name %q does not start with the id", file.Name)
				}
				assertGolden(t, host, fixture.agent.ID, file.Body)
			})
		}
	}
}

func TestRender_Errors(t *testing.T) {
	t.Parallel()

	good := fixtureAgents()[1].agent
	testCases := []struct {
		name   string
		host   Host
		mutate func(*knowledge.Subagent)
		want   error
	}{
		{"unknown host", "vim", func(*knowledge.Subagent) {}, ErrUnknownHost},
		{
			"unknown tier",
			HostClaude,
			func(agent *knowledge.Subagent) { agent.Tier = "huge" },
			ErrUnknownTier,
		},
		{
			"unknown tier on opencode",
			HostOpencode,
			func(agent *knowledge.Subagent) { agent.Tier = "" },
			ErrUnknownTier,
		},
		{
			"unknown access",
			HostClaude,
			func(agent *knowledge.Subagent) { agent.Access = "root" },
			ErrUnknownAccess,
		},
		{
			"unknown tool",
			HostClaude,
			func(agent *knowledge.Subagent) { agent.DenyTools = []string{"gpu"} },
			ErrUnknownTool,
		},
		{
			"unknown tool on opencode",
			HostOpencode,
			func(agent *knowledge.Subagent) { agent.DenyTools = []string{"gpu"} },
			ErrUnknownTool,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := good
			testCase.mutate(&agent)
			if _, err := Render(testCase.host, agent, "body"); !errors.Is(err, testCase.want) {
				t.Fatalf("err = %v, want %v", err, testCase.want)
			}
		})
	}
}

func TestHosts_AreSortedAndRenderable(t *testing.T) {
	t.Parallel()

	hosts := Hosts()
	if !slices.IsSorted(hosts) || len(hosts) == 0 {
		t.Fatalf("Hosts() = %v, want a sorted non-empty list", hosts)
	}
	for _, host := range hosts {
		if _, err := Render(host, fixtureAgents()[1].agent, "body"); err != nil {
			t.Errorf("host %q: %v", host, err)
		}
	}
}

func TestRender_RejectsUnsafeText(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		description string
		body        string
	}{
		{"invalid UTF-8 body", "d", "ok \xc3"},
		{"invalid UTF-8 description", "d\xc3", "b"},
		{"newline in description", "a\nb", "b"},
		{"leading newline in description", "\n0", "b"},
		{"carriage return in description", "a\rb", "b"},
	}
	for _, host := range Hosts() {
		for _, testCase := range testCases {
			t.Run(string(host)+"/"+testCase.name, func(t *testing.T) {
				t.Parallel()
				agent := fixtureAgents()[1].agent
				agent.Description = testCase.description
				if _, err := Render(host, agent, testCase.body); !errors.Is(err, ErrUnsafeText) {
					t.Fatalf("err = %v, want %v", err, ErrUnsafeText)
				}
			})
		}
	}
}

func TestRender_LoadSkillsLine(t *testing.T) {
	t.Parallel()

	const lead = "Load these skills first when installed: "
	testCases := []struct {
		name    string
		host    Host
		preload []string
		load    []string
		want    string
	}{
		{
			"claude leaves preloads out",
			HostClaude,
			[]string{"a"},
			[]string{"b"},
			lead + "`b`.\n\nbody",
		},
		{"claude all preloaded", HostClaude, []string{"a"}, []string{"a"}, "-->\nbody"},
		{"codex lists both", HostCodex, []string{"a"}, []string{"b"}, lead + "`a`, `b`.\n\nbody"},
		{
			"opencode lists both",
			HostOpencode,
			[]string{"a"},
			[]string{"b"},
			lead + "`a`, `b`.\n\nbody",
		},
		{"no skills", HostOpencode, nil, nil, "-->\nbody"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[1].agent
			agent.PreloadSkills, agent.LoadSkills = testCase.preload, testCase.load
			file, err := Render(testCase.host, agent, "body")
			if err != nil {
				t.Fatalf("Render: %v", err)
			}
			got := string(file.Body)
			if !strings.Contains(got, testCase.want) ||
				(strings.HasPrefix(testCase.want, lead) != strings.Contains(got, lead)) {
				t.Errorf("want %q in:\n%s", testCase.want, got)
			}
		})
	}
}
