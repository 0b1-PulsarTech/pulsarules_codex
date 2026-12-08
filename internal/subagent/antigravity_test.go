package subagent

import (
	"errors"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestAntigravityModel(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		tier    knowledge.SubagentTier
		want    string
		wantErr error
	}{
		{"fast", knowledge.TierFast, "flash", nil},
		{"standard", knowledge.TierStandard, "pro", nil},
		{"deep", knowledge.TierDeep, "pro", nil},
		{"unknown", "huge", "", ErrUnknownTier},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, err := antigravityModel(testCase.tier)
			if !errors.Is(err, testCase.wantErr) || got != testCase.want {
				t.Fatalf("antigravityModel() = %q, %v; want %q, %v",
					got, err, testCase.want, testCase.wantErr)
			}
		})
	}
}

func TestRenderAntigravity_Fields(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		index      int
		wantModel  string
		wantSkills []any
		wantInBody []string
	}{
		{
			"read-only", 0, "pro",
			[]any{"skills/verification-before-done"},
			[]string{"You are read-only", "Do not fetch web pages"},
		},
		{"writer", 1, "pro", nil, nil},
		{
			"plan-file without shell", 2, "flash", nil,
			[]string{"Do not run shell commands", "Do not fetch web pages"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			agent := fixtureAgents()[testCase.index].agent
			file, err := renderAntigravity(agent, "body", nil)
			if err != nil {
				t.Fatalf("renderAntigravity: %v", err)
			}
			front := frontmatterOf(t, string(file.Body))
			if front["name"] != agent.ID || front["model"] != testCase.wantModel {
				t.Errorf("front = %v", front)
			}
			if front["subagent"] != true || front["mainAgent"] != false {
				t.Errorf("subagent/mainAgent = %v/%v", front["subagent"], front["mainAgent"])
			}
			if _, has := front["tools"]; has {
				t.Errorf("tools = %v, want no allow-list: the docs give no id list", front["tools"])
			}
			skills, _ := front["skills"].([]any)
			if len(skills) != len(testCase.wantSkills) {
				t.Fatalf("skills = %v, want %v", skills, testCase.wantSkills)
			}
			for idx, want := range testCase.wantSkills {
				if skills[idx] != want {
					t.Errorf("skills[%d] = %v, want %v", idx, skills[idx], want)
				}
			}
			for _, want := range testCase.wantInBody {
				if !strings.Contains(string(file.Body), want) {
					t.Errorf("body lacks %q:\n%s", want, file.Body)
				}
			}
		})
	}
}
