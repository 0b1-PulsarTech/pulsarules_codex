package listingcheck

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/loadbefore"
)

func TestDescriptions(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("x", MaxDescription+1)
	testCases := []struct {
		name string
		idx  *knowledge.Index
		want string
	}{
		{
			name: "at the cap",
			idx: &knowledge.Index{Skills: []knowledge.Skill{
				{ID: "go-style", Description: strings.Repeat("x", MaxDescription)},
			}},
		},
		{
			name: "skill over the cap",
			idx:  &knowledge.Index{Skills: []knowledge.Skill{{ID: "go-style", Description: long}}},
			want: `skill "go-style" description is 301 characters, over the 300 cap`,
		},
		{
			name: "generated skill over the cap",
			idx: &knowledge.Index{
				Generated: []knowledge.Skill{{ID: "dart-navigation", Description: long}},
			},
			want: `skill "dart-navigation" description is 301 characters, over the 300 cap`,
		},
		{
			name: "subagent over the cap",
			idx: &knowledge.Index{
				Subagents: []knowledge.Subagent{{ID: "planner", Description: long}},
			},
			want: `subagent "planner" description is 301 characters, over the 300 cap`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertProblem(t, Descriptions(testCase.idx), testCase.want)
		})
	}
}

type hiddenCase struct {
	name string
	idx  *knowledge.Index
	want string
}

func TestHidden(t *testing.T) {
	t.Parallel()

	for _, testCase := range slices.Concat(hiddenRouting(), hiddenLoading(), hiddenGated()) {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertProblem(t, Hidden(testCase.idx), testCase.want)
		})
	}
}

func hiddenRouting() []hiddenCase {
	hidden := knowledge.Skill{ID: "niche", HideFromModel: true}
	return []hiddenCase{
		{
			name: "hidden and unrouted",
			idx:  &knowledge.Index{Skills: []knowledge.Skill{hidden}},
		},
		{
			name: "visible and routed",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{{ID: "niche"}},
				Router: knowledge.RouterSpec{Dispatch: []knowledge.RouterDispatchRow{
					{Skills: []string{"niche"}},
				}},
			},
		},
		{
			name: "hidden and dispatched",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{hidden},
				Router: knowledge.RouterSpec{Dispatch: []knowledge.RouterDispatchRow{
					{Skills: []string{"niche"}},
				}},
			},
			want: `skill "niche" is hidden from the model but the router names it`,
		},
		{
			name: "hidden and in the baseline",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{hidden},
				Router: knowledge.RouterSpec{Baseline: knowledge.RouterBaseline{
					CommitLast: []knowledge.RouterBaselineEntry{{Skill: "niche"}},
				}},
			},
			want: `skill "niche" is hidden from the model but the router names it`,
		},
		{
			name: "hidden and in the order",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{hidden},
				Router: knowledge.RouterSpec{Order: []knowledge.RouterOrderStep{
					{Skills: []string{"niche"}},
				}},
			},
			want: `skill "niche" is hidden from the model but the router names it`,
		},
	}
}

func hiddenLoading() []hiddenCase {
	hidden := knowledge.Skill{ID: "niche", HideFromModel: true}
	return []hiddenCase{
		{
			name: "hidden and always loaded",
			idx: &knowledge.Index{Skills: []knowledge.Skill{
				{ID: "niche", HideFromModel: true, AlwaysLoad: true},
			}},
			want: `skill "niche" is hidden from the model but is always loaded`,
		},
		{
			name: "hidden and loaded by a subagent",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{hidden},
				Subagents: []knowledge.Subagent{
					{ID: "planner", LoadSkills: []string{"niche"}},
				},
			},
			want: `skill "niche" is hidden from the model but subagent "planner" loads it`,
		},
		{
			name: "hidden and preloaded by role",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{
					{ID: "niche", HideFromModel: true, Role: knowledge.RoleStyle},
				},
				Subagents: []knowledge.Subagent{
					{ID: "planner", PreloadRoles: []string{knowledge.RoleStyle}},
				},
			},
			want: `skill "niche" is hidden from the model but subagent "planner" loads it`,
		},
		{
			name: "hidden and composed by a skill",
			idx: &knowledge.Index{Skills: []knowledge.Skill{
				hidden, {ID: "other", ComposeSkills: []string{"niche"}},
			}},
			want: `skill "niche" is hidden from the model but skill "other" composes it`,
		},
	}
}

func hiddenGated() []hiddenCase {
	return []hiddenCase{
		{
			name: "hidden and gated by load_before",
			idx: &knowledge.Index{Skills: []knowledge.Skill{{
				ID: "niche", HideFromModel: true,
				LoadBefore: loadbefore.Spec{Paths: []string{"**/niche/**"}},
			}}},
			want: `skill "niche" is hidden from the model but a load_before gate demands it`,
		},
		{
			name: "hidden and generated",
			idx: &knowledge.Index{Generated: []knowledge.Skill{
				{ID: "dart-navigation", HideFromModel: true},
			}},
			want: `generated skill "dart-navigation" cannot set hide_from_model`,
		},
	}
}

func TestHidden_NamedInABody(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		path string
		body string
		want string
	}{
		{name: "unnamed", path: "skills/other.md", body: "Nothing here."},
		{
			name: "skill body links it",
			path: "skills/other.md", body: "See [[niche]] first.",
			want: `skill "niche" is hidden from the model but skill "other" body names it`,
		},
		{
			name: "skill body backticks it",
			path: "skills/other.md", body: "Load `niche` first.",
			want: `skill "niche" is hidden from the model but skill "other" body names it`,
		},
		{
			name: "rule body links an anchor",
			path: "rules/process/law.md", body: "See [[niche#part]].",
			want: `skill "niche" is hidden from the model but rule "law" body names it`,
		},
		{
			name: "subagent body backticks it",
			path: "subagents/scout.md", body: "Use `niche`.",
			want: `skill "niche" is hidden from the model but subagent "scout" body names it`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := loadFixture(t, testCase.path, testCase.body)
			assertProblem(t, Hidden(idx), testCase.want)
		})
	}
}

func loadFixture(t *testing.T, bodyPath, body string) *knowledge.Index {
	t.Helper()

	root := t.TempDir()
	standards := filepath.Join(root, "knowledge", "standards")
	for _, dir := range []string{"rules/process", "patterns", "workflows", "skills", "subagents"} {
		if err := os.MkdirAll(filepath.Join(standards, dir), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", dir, err)
		}
	}
	yaml := "skills:\n  - id: niche\n    name: Niche\n    description: d\n    hide_from_model: true\n" +
		"  - id: other\n    name: Other\n    description: d\n"
	files := map[string]string{
		"skills.yaml":          yaml,
		"skills/niche.md":      "---\nid: niche\nname: Niche\n---\n\nBody.\n",
		"skills/other.md":      "---\nid: other\nname: Other\n---\n\nBody.\n",
		"rules/process/law.md": "---\nid: law\nname: Law\ndescription: d\n---\n\n# Law\n",
		"subagents/scout.md":   "---\nid: scout\nname: Scout\ndescription: d\ntier: fast\naccess: read-only\norder: 1\n---\n\nBody.\n",
	}
	front, _, _ := strings.Cut(files[bodyPath], "\n---\n")
	files[bodyPath] = front + "\n---\n\n" + body + "\n"
	for path, text := range files {
		if err := os.WriteFile(filepath.Join(standards, path), []byte(text), 0o644); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
	}
	idx, _, err := knowledge.Load(root)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return idx
}

func assertProblem(t *testing.T, got []string, want string) {
	t.Helper()

	if want == "" {
		if len(got) != 0 {
			t.Fatalf("problems = %v, want none", got)
		}
		return
	}
	if len(got) != 1 || got[0] != want {
		t.Fatalf("problems = %q, want [%q]", got, want)
	}
}

func TestRealIndex(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	if got := Hidden(idx); len(got) != 0 {
		t.Fatalf("Hidden() = %v, want none", got)
	}
	if got := Descriptions(idx); len(got) != 0 {
		t.Fatalf("Descriptions() = %v, want none", got)
	}
}
