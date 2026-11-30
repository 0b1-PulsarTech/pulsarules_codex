package host

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
)

type preloadCase struct {
	name      string
	languages detect.Set
	tools     []string
	global    bool
	want      map[string][]string
	wantNot   map[string][]string
}

func agentSkillsLine(tb testing.TB, claudeDir, agent string) string {
	tb.Helper()
	//nolint:gosec // a path under a test temp dir.
	raw, err := os.ReadFile(filepath.Join(claudeDir, "agents", agent+".md"))
	if err != nil {
		tb.Fatalf("read agent %s: %v", agent, err)
	}
	var skills []string
	fences := 0
	for line := range strings.SplitSeq(string(raw), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "---" {
			fences++
		}
		if fences == 2 {
			break
		}
		if id, ok := strings.CutPrefix(trimmed, "- "); ok {
			skills = append(skills, id)
		}
	}
	return strings.Join(skills, " ")
}

func preloadCases() []preloadCase {
	both := []string{"gopls-navigation", "dart-navigation", "go-style", "dart-style"}
	return []preloadCase{
		{
			name:      "go project",
			languages: detect.NewSet(language.Go),
			tools:     []string{"gopls"},
			want: map[string][]string{
				"implementer": {"verification-before-done", "gopls-navigation", "go-style"},
				"reviewer":    {"gopls-navigation"},
			},
			wantNot: map[string][]string{"implementer": {"dart-navigation", "dart-style"}},
		},
		{
			name:      "dart project",
			languages: detect.NewSet(language.Dart),
			tools:     []string{"dart"},
			want: map[string][]string{
				"implementer": {"dart-navigation", "dart-style"},
				"reviewer":    {"dart-navigation"},
			},
			wantNot: map[string][]string{"implementer": {"gopls-navigation", "go-style"}},
		},
		{
			name:      "mixed project",
			languages: detect.NewSet(language.Go, language.Dart),
			tools:     []string{"gopls", "dart"},
			want:      map[string][]string{"implementer": both},
		},
		{
			name:      "global install carries every installed language",
			languages: detect.NewSet(detect.All()...),
			tools:     []string{"gopls", "dart"},
			global:    true,
			want:      map[string][]string{"implementer": both},
		},
		{
			name:      "go project without gopls on PATH",
			languages: detect.NewSet(language.Go),
			want:      map[string][]string{"implementer": {"go-style"}},
			wantNot:   map[string][]string{"implementer": {"gopls-navigation"}},
		},
	}
}

//nolint:paralleltest // fakeToolsOnPath needs t.Setenv, which bars t.Parallel.
func TestClaudeInstall_PreloadsNavigationAndStyle(t *testing.T) {
	for _, testCase := range preloadCases() {
		t.Run(testCase.name, func(t *testing.T) {
			fakeToolsOnPath(t, testCase.tools...)
			base := t.TempDir()
			ids := []string{"go-style", "dart-style", "verification-before-done"}
			ctx := newTestContext(t, base, ids)
			ctx.Languages = testCase.languages
			ctx.NoMCP = false
			ctx.Subagents = []string{"implementer", "reviewer"}
			claudeDir := filepath.Join(base, ".claude")
			if testCase.global {
				ctx.Global = true
				ctx.ClaudeDir = claudeDir
			}
			if _, err := (claudeTarget{}).Install(ctx); err != nil {
				t.Fatalf("Install: %v", err)
			}
			for agent, want := range testCase.want {
				line := agentSkillsLine(t, claudeDir, agent)
				if !strings.Contains(line, strings.Join(want, " ")) {
					t.Errorf("%s skills = %q, want them in order %v", agent, line, want)
				}
			}
			for agent, unwanted := range testCase.wantNot {
				line := agentSkillsLine(t, claudeDir, agent)
				for _, id := range unwanted {
					if strings.Contains(line, id) {
						t.Errorf("%s skills = %q, must not hold %q", agent, line, id)
					}
				}
			}
		})
	}
}
