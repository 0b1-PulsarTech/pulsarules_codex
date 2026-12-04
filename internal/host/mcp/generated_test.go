package mcp

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func generatedIndex() *knowledge.Index {
	return &knowledge.Index{Generated: []knowledge.Skill{
		{ID: "gopls-navigation", Languages: []string{"go"}, Binary: "gopls"},
		{ID: "dart-navigation", Languages: []string{"dart"}, Binary: "dart"},
		{ID: "any-navigation"},
	}}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestPlanned(t *testing.T) {
	testCases := []struct {
		name        string
		languages   detect.Set
		tools       []string
		wantPlanned []string
		wantMissing []string
	}{
		{
			"no tools",
			detect.NewSet(language.Go),
			nil,
			[]string{"any-navigation"},
			[]string{"gopls-navigation"},
		},
		{
			"go with gopls",
			detect.NewSet(language.Go),
			[]string{"gopls"},
			[]string{"gopls-navigation", "any-navigation"},
			nil,
		},
		{
			"dart only",
			detect.NewSet(language.Dart),
			[]string{"gopls", "dart"},
			[]string{"dart-navigation", "any-navigation"},
			nil,
		},
		{
			"mixed without dart",
			detect.NewSet(language.Go, language.Dart),
			[]string{"gopls"},
			[]string{"gopls-navigation", "any-navigation"},
			[]string{"dart-navigation"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fakeOnPath(t, testCase.tools...)
			wired := WiredLanguages(testCase.languages, nil)
			planned, missing := Planned(generatedIndex(), testCase.languages, wired)
			if got := skillIDs(planned); !slices.Equal(got, testCase.wantPlanned) {
				t.Errorf("planned = %v, want %v", got, testCase.wantPlanned)
			}
			if got := skillIDs(missing); !slices.Equal(got, testCase.wantMissing) {
				t.Errorf("missing = %v, want %v", got, testCase.wantMissing)
			}
		})
	}
}

func skillIDs(skills []knowledge.Skill) []string {
	ids := make([]string, 0, len(skills))
	for _, skill := range skills {
		ids = append(ids, skill.ID)
	}
	return ids
}

func TestGeneratedIDs(t *testing.T) {
	t.Parallel()

	want := []string{"gopls-navigation", "dart-navigation", "any-navigation"}
	if got := GeneratedIDs(generatedIndex()); !slices.Equal(got, want) {
		t.Errorf("GeneratedIDs = %v, want %v", got, want)
	}
}

func TestGenerateSkill(t *testing.T) {
	t.Parallel()

	skill := knowledge.Skill{ID: "dart-navigation", Description: "Navigate Dart", Binary: "dart"}
	testCases := []struct {
		name      string
		templates fstest.MapFS
		reference string
		wantErr   string
		wantText  []string
	}{
		{
			name: "frontmatter comes from the skill",
			templates: fstest.MapFS{
				"skills/dart-navigation.header.md": {Data: []byte("# Dart navigation\n")},
			},
			wantText: []string{
				"name: dart-navigation\ndescription: Navigate Dart\n---\n\n# Dart navigation",
			},
		},
		{
			name: "reference is appended",
			templates: fstest.MapFS{
				"skills/dart-navigation.header.md": {Data: []byte("# Dart navigation\n")},
			},
			reference: "Use lsp.\n",
			wantText:  []string{"## Full dart MCP reference\n\nUse lsp."},
		},
		{
			name:      "missing header",
			templates: fstest.MapFS{},
			wantErr:   "read dart-navigation header template",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			skillsDir := t.TempDir()
			_, err := GenerateSkill(
				testCase.templates,
				skill,
				testCase.reference,
				skillsDir,
				gitignore.ModeGitignore,
			)
			if testCase.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), testCase.wantErr) {
					t.Fatalf("GenerateSkill err = %v, want %q", err, testCase.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("GenerateSkill: %v", err)
			}
			raw, readErr := os.ReadFile(
				filepath.Join(skillsDir, "dart-navigation", "SKILL.md"),
			) //nolint:gosec // temp dir.
			if readErr != nil {
				t.Fatalf("read generated skill: %v", readErr)
			}
			for _, want := range testCase.wantText {
				if !strings.Contains(string(raw), want) {
					t.Errorf("generated skill = %q, want it to contain %q", raw, want)
				}
			}
		})
	}
}

func TestGenerateSkill_Gitignore(t *testing.T) {
	t.Parallel()

	templates := fstest.MapFS{"skills/x.header.md": {Data: []byte("# x\n")}}
	skillsDir := t.TempDir()
	if _, err := GenerateSkill(
		templates,
		knowledge.Skill{ID: "x"},
		"",
		skillsDir,
		gitignore.ModeGitignore,
	); err != nil {
		t.Fatalf("GenerateSkill: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join(skillsDir, "x", ".gitignore")) //nolint:gosec // temp dir.
	if err != nil {
		t.Fatalf("read .gitignore: %v", err)
	}
	if want := "# " + ownedfile.Marker + "\nSKILL.md\n.gitignore\n"; string(raw) != want {
		t.Errorf(".gitignore content = %q, want %q", raw, want)
	}
}

func TestReference_NoArgs(t *testing.T) {
	t.Parallel()

	got, err := Reference(knowledge.Skill{ID: "dart-navigation", Binary: "dart"})
	if err != nil || got != "" {
		t.Errorf("Reference = %q, %v, want empty", got, err)
	}
}

//nolint:paralleltest // fakeOnPath needs t.Setenv, which bars t.Parallel.
func TestReference_Failure(t *testing.T) {
	t.Setenv("PATH", "")
	_, err := Reference(knowledge.Skill{Binary: "gopls", ReferenceArgs: []string{"mcp"}})
	if err == nil {
		t.Error("Reference with no binary on PATH = nil error, want one")
	}
}
