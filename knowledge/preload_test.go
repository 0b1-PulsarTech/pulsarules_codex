package knowledge

import (
	"slices"
	"testing"
)

func preloadIndex(t *testing.T) *Index {
	t.Helper()
	idx := mustIndex(t,
		Skill{ID: "go-style", Order: 10, Languages: []string{"go"}, Role: RoleStyle},
		Skill{ID: "dart-style", Order: 11, Languages: []string{"dart"}, Role: RoleStyle},
		Skill{ID: "commits", Order: 90},
		Skill{ID: "verification-before-done", Order: 95},
	)
	idx.Generated = []Skill{
		{ID: "gopls-navigation", Order: 5, Languages: []string{"go"}, Role: RoleNavigation},
		{ID: "dart-navigation", Order: 6, Languages: []string{"dart"}, Role: RoleNavigation},
	}
	return idx
}

func TestIndex_Preloads(t *testing.T) {
	t.Parallel()

	idx := preloadIndex(t)
	writer := Subagent{
		PreloadSkills: []string{"verification-before-done"},
		PreloadRoles:  []string{RoleNavigation, RoleStyle},
	}
	reader := Subagent{PreloadRoles: []string{RoleNavigation}}
	bare := Subagent{PreloadSkills: []string{"commits"}}
	onlyNav := func(id string) bool { return id != "go-style" && id != "dart-navigation" }
	testCases := []struct {
		name      string
		agent     Subagent
		languages []string
		installed func(string) bool
		want      []string
	}{
		{
			"go writer", writer,
			[]string{"go"},
			nil,
			[]string{"verification-before-done", "gopls-navigation", "go-style"},
		},
		{
			"dart writer", writer,
			[]string{"dart"},
			nil,
			[]string{"verification-before-done", "dart-navigation", "dart-style"},
		},
		{
			"mixed writer", writer,
			[]string{"go", "dart"},
			nil,
			[]string{
				"verification-before-done", "gopls-navigation", "dart-navigation",
				"go-style", "dart-style",
			},
		},
		{"go reader", reader, []string{"go"}, nil, []string{"gopls-navigation"}},
		{"no language means no language skill", reader, nil, nil, nil},
		{
			"every language, as a global install passes", reader,
			[]string{"go", "dart"},
			nil,
			[]string{"gopls-navigation", "dart-navigation"},
		},
		{"no roles", bare, []string{"go"}, nil, []string{"commits"}},
		{
			"only installed skills", writer,
			[]string{"go", "dart"},
			onlyNav,
			[]string{"verification-before-done", "gopls-navigation", "dart-style"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := idx.Preloads(testCase.agent, testCase.languages, testCase.installed)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Preloads = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestIndex_KnownSkill(t *testing.T) {
	t.Parallel()

	idx := preloadIndex(t)
	testCases := []struct {
		id   string
		want bool
	}{
		{"go-style", true},
		{"gopls-navigation", true},
		{"missing", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.id, func(t *testing.T) {
			t.Parallel()
			if got := idx.KnownSkill(testCase.id); got != testCase.want {
				t.Errorf("KnownSkill(%q) = %v, want %v", testCase.id, got, testCase.want)
			}
		})
	}
}
