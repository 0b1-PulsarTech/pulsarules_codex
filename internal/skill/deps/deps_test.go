package deps

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func loadIndex(tb testing.TB) *knowledge.Index {
	tb.Helper()

	idx, _, err := knowledge.Load("")
	if err != nil {
		tb.Fatalf("load knowledge: %v", err)
	}
	return idx
}

func TestMentions(t *testing.T) {
	t.Parallel()

	idx := loadIndex(t)
	got := Mentions(idx, "agent-orchestration")
	if !slices.Contains(got, "git-history") {
		t.Errorf("Mentions(agent-orchestration) = %v, want git-history", got)
	}
	if slices.Contains(got, "agent-orchestration") {
		t.Errorf("Mentions(agent-orchestration) = %v, lists the skill itself", got)
	}
}

func TestWarnings(t *testing.T) {
	t.Parallel()

	idx := loadIndex(t)
	testCases := []struct {
		name string
		plan Plan
		want string
	}{
		{
			name: "a mentioned skill left out of an explicit list",
			plan: Plan{
				Asked:    []string{"agent-orchestration"},
				Selected: []string{"agent-orchestration"},
			},
			want: "skill agent-orchestration mentions git-history, which is not installed",
		},
		{
			name: "mentions are silent without an explicit list",
			plan: Plan{Selected: []string{"agent-orchestration"}},
		},
		{
			name: "installed on disk satisfies a mention",
			plan: Plan{
				Asked: []string{"agent-orchestration"}, Installed: []string{"git-history"},
			},
		},
		{
			name: "hooks need the router",
			plan: Plan{Hooks: true, Installed: []string{"commits"}},
			want: "hooks need skill project-router, which is not installed",
		},
		{
			name: "hooks with the router installed",
			plan: Plan{Hooks: true, Installed: []string{"project-router", "commits"}},
		},
		{
			name: "gate of an absent skill",
			plan: Plan{Hooks: true, Installed: []string{"project-router"}},
			want: "skill gates are inactive for",
		},
		{
			name: "subagent preload not installed",
			plan: Plan{Subagents: []string{"implementer"}, Installed: []string{"project-router"}},
			want: "subagent implementer preloads verification-before-done, which is not installed",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			testCase.plan.Index = idx
			got := strings.Join(Warnings(testCase.plan), "\n")
			if testCase.want == "" {
				if strings.Contains(got, "mentions") {
					t.Errorf("Warnings = %q, want no mention warning", got)
				}
				return
			}
			if !strings.Contains(got, testCase.want) {
				t.Errorf("Warnings = %q, want it to contain %q", got, testCase.want)
			}
		})
	}
}

func TestPreloads(t *testing.T) {
	t.Parallel()

	idx := loadIndex(t)
	got := Preloads(idx, []string{"implementer", "unknown"})
	if !slices.Contains(got, "verification-before-done") {
		t.Errorf("Preloads = %v, want verification-before-done", got)
	}
}

func TestDangling(t *testing.T) {
	t.Parallel()

	if got := Dangling(loadIndex(t)); len(got) != 0 {
		t.Errorf("Dangling on the shipped knowledge = %v, want none", got)
	}
	if got := danglingIn("a", "x see `nope-skill` and see `commits`", func(id string) bool {
		return id == "commits"
	}); len(got) != 1 || !strings.Contains(got[0], "nope-skill") {
		t.Errorf("danglingIn = %v, want one problem naming nope-skill", got)
	}
}
