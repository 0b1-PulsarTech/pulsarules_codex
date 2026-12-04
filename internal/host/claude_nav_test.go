package host

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestNavigationSkills_Branches(t *testing.T) {
	testCases := []struct {
		name       string
		languages  detect.Set
		tools      []string
		wantSkills []string
		wantWarn   bool
	}{
		{
			name:      "no language detected",
			languages: detect.NewSet(),
			tools:     []string{"gopls", "dart"},
		},
		{
			name:       "go with gopls on PATH",
			languages:  detect.NewSet(language.Go),
			tools:      []string{"gopls", "dart"},
			wantSkills: []string{"gopls-navigation"},
		},
		{
			name:      "go without gopls on PATH",
			languages: detect.NewSet(language.Go),
			tools:     []string{"dart"},
			wantWarn:  true,
		},
		{
			name:       "dart with dart on PATH",
			languages:  detect.NewSet(language.Dart),
			tools:      []string{"gopls", "dart"},
			wantSkills: []string{"dart-navigation"},
		},
		{
			name:      "dart without dart on PATH is silent here",
			languages: detect.NewSet(language.Dart),
			tools:     []string{"gopls"},
		},
		{
			name:       "mixed",
			languages:  detect.NewSet(language.Go, language.Dart),
			tools:      []string{"gopls", "dart"},
			wantSkills: []string{"gopls-navigation", "dart-navigation"},
		},
	}
	for _, testCase := range testCases {
		//nolint:paralleltest // shares the process PATH.
		t.Run(testCase.name, func(t *testing.T) {
			fakeToolsOnPath(t, testCase.tools...)
			ctx := newTestContext(t, t.TempDir(), []string{"go-style"})
			ctx.Languages = testCase.languages

			var report Report
			dest := t.TempDir()
			if err := navigationSkills(ctx, dest, &report); err != nil {
				t.Fatalf("navigationSkills: %v", err)
			}
			for _, id := range mcp.GeneratedIDs(ctx.Index) {
				_, statErr := os.Stat(filepath.Join(dest, id, "SKILL.md"))
				if generated := statErr == nil; generated != slices.Contains(
					testCase.wantSkills,
					id,
				) {
					t.Errorf("skill %s generated = %v, want %v", id, generated, !generated)
				}
			}
			warned := strings.Contains(strings.Join(report.Warnings, "\n"), noGoplsWarning())
			if warned != testCase.wantWarn {
				t.Errorf("warned = %v, want %v (%v)", warned, testCase.wantWarn, report.Warnings)
			}
		})
	}
}

func dartSkill(tb testing.TB, ctx Context) knowledge.Skill {
	tb.Helper()
	for _, skill := range ctx.Index.Generated {
		if skill.ID == "dart-navigation" {
			return skill
		}
	}
	tb.Fatal("dart-navigation is not a generated skill")
	return knowledge.Skill{}
}
