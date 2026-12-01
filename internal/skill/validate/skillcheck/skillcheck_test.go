package skillcheck

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRoles(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		idx  *knowledge.Index
		want string
	}{
		{
			name: "no role",
			idx:  &knowledge.Index{Skills: []knowledge.Skill{{ID: "go-style"}}},
		},
		{
			name: "known roles",
			idx: &knowledge.Index{
				Skills: []knowledge.Skill{{ID: "go-style", Role: knowledge.RoleStyle}},
				Generated: []knowledge.Skill{
					{ID: "gopls-navigation", Role: knowledge.RoleNavigation},
				},
			},
		},
		{
			name: "typo on a standard skill",
			idx:  &knowledge.Index{Skills: []knowledge.Skill{{ID: "go-style", Role: "styel"}}},
			want: `skill "go-style" has role "styel", want navigation or style`,
		},
		{
			name: "typo on a generated skill",
			idx: &knowledge.Index{
				Generated: []knowledge.Skill{{ID: "dart-navigation", Role: "nav"}},
			},
			want: `generated skill "dart-navigation" has role "nav", want navigation or style`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertProblem(t, Roles(testCase.idx), testCase.want)
		})
	}
}

func TestGenerated(t *testing.T) {
	t.Parallel()

	templates := fstest.MapFS{
		"skills/dart-navigation.header.md": {Data: []byte("# x\n")},
		"skills/go-style.header.md":        {Data: []byte("# x\n")},
	}
	standard := []knowledge.Skill{{ID: "go-style"}}
	testCases := []struct {
		name      string
		generated []knowledge.Skill
		want      string
	}{
		{
			name:      "valid",
			generated: []knowledge.Skill{{ID: "dart-navigation", Languages: []string{"dart"}}},
		},
		{
			name:      "duplicates a standard id",
			generated: []knowledge.Skill{{ID: "go-style", Languages: []string{"go"}}},
			want:      `generated skill "go-style" duplicates a standard skill`,
		},
		{
			name:      "no template",
			generated: []knowledge.Skill{{ID: "gopls-navigation", Languages: []string{"go"}}},
			want:      `generated skill "gopls-navigation" has no template skills/gopls-navigation.header.md`,
		},
		{
			name:      "unknown language",
			generated: []knowledge.Skill{{ID: "dart-navigation", Languages: []string{"dartt"}}},
			want:      `generated skill "dart-navigation" has unknown language "dartt"`,
		},
		{
			name: "duplicates another generated id",
			generated: []knowledge.Skill{
				{ID: "dart-navigation", Languages: []string{"dart"}},
				{ID: "dart-navigation", Languages: []string{"dart"}},
			},
			want: `generated skill "dart-navigation" is listed twice`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := &knowledge.Index{Skills: standard, Generated: testCase.generated}
			assertProblem(t, Generated(templates)(idx), testCase.want)
		})
	}
}

func assertProblem(t *testing.T, problems []string, want string) {
	t.Helper()

	if want == "" {
		if len(problems) != 0 {
			t.Errorf("problems = %v, want none", problems)
		}
		return
	}
	if len(problems) != 1 || !strings.Contains(problems[0], want) {
		t.Errorf("problems = %v, want one containing %q", problems, want)
	}
}
