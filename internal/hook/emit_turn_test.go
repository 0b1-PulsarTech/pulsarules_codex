package hook

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func TestDispatchPreSearch(t *testing.T) {
	t.Parallel()

	const goGlob = `"pattern":"foo","glob":"*.go"`
	ready := preSearchFixture{hasGoMod: true, hasGoplsSkill: true}
	testCases := []struct {
		name      string
		toolName  string
		toolInput string
		fixture   preSearchFixture
		wantFire  bool
	}{
		{
			name: "grep on go glob fires", toolName: "Grep", toolInput: goGlob,
			fixture: ready, wantFire: true,
		},
		{
			name: "bash grep command fires", toolName: "Bash",
			toolInput: `"command":"grep -rn foo ."`, fixture: ready, wantFire: true,
		},
		{
			name: "grep on markdown stays silent", toolName: "Grep",
			toolInput: `"pattern":"foo","glob":"*.md"`, fixture: ready,
		},
		{
			name: "no go.mod stays silent", toolName: "Grep", toolInput: goGlob,
			fixture: preSearchFixture{hasGoplsSkill: true},
		},
		{
			name: "gopls-navigation not installed stays silent", toolName: "Grep",
			toolInput: goGlob, fixture: preSearchFixture{hasGoMod: true},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir, skillsDir := preSearchProjectDir(t, testCase.fixture)
			disp, out := dispatchCapture(Deps{ProjectDir: dir, SkillsDir: skillsDir})
			payload := fmt.Sprintf(
				`{"tool_name":%q,"tool_input":{%s},"session_id":%q}`,
				testCase.toolName, testCase.toolInput, uniqueSessionID(t),
			)
			_ = disp.Dispatch("pre-search", []byte(payload))
			if !testCase.wantFire {
				if strings.TrimSpace(out.String()) != "" {
					t.Errorf("expected no output, got %q", out.String())
				}
				return
			}
			ctx := extractContext(t, out.String())
			if !strings.Contains(ctx, "pre-search gopls reminder") {
				t.Errorf("missing reminder text:\n%s", ctx)
			}
		})
	}
}

type preSearchFixture struct {
	hasGoMod      bool
	hasGoplsSkill bool
}

func preSearchProjectDir(t *testing.T, fixture preSearchFixture) (dir, skillsDir string) {
	t.Helper()
	dir = t.TempDir()
	if fixture.hasGoMod {
		if err := os.WriteFile(
			filepath.Join(dir, "go.mod"),
			[]byte("module x\n"),
			0o600,
		); err != nil {
			t.Fatalf("write go.mod: %v", err)
		}
	}
	skillsDir = filepath.Join(dir, ".claude", "skills")
	if fixture.hasGoplsSkill {
		installSkillFixture(t, skillsDir, "gopls-navigation")
	}
	return dir, skillsDir
}

func TestDispatchPreSearchOncePerSession(t *testing.T) {
	t.Parallel()

	dir, skillsDir := preSearchProjectDir(t, preSearchFixture{hasGoMod: true, hasGoplsSkill: true})
	id := uniqueSessionID(t)
	payload := fmt.Appendf(
		nil,
		`{"tool_name":"Grep","tool_input":{"pattern":"foo","glob":"*.go"},"session_id":%q}`,
		id,
	)
	disp, out := dispatchCapture(Deps{ProjectDir: dir, SkillsDir: skillsDir})

	_ = disp.Dispatch("pre-search", payload)
	if !strings.Contains(extractContext(t, out.String()), "pre-search gopls reminder") {
		t.Fatalf("first call did not fire: %q", out.String())
	}
	out.Reset()
	_ = disp.Dispatch("pre-search", payload)
	if strings.Contains(out.String(), "pre-search gopls reminder") {
		t.Errorf("second call fired again: %q", out.String())
	}
}

func TestFormatChanges(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		path    string
		oldPath string
		want    string
	}{
		{"arrow in untracked name", "a -> b.go", "", "?? \"a -> b.go\""},
		{"arrow in old path", "y.go", "x -> m.go", "?? \"x -> m.go\" -> y.go"},
		{"rename with newline in new path", "n\new.go", "old.go", "?? old.go -> \"n\\new.go\""},
		{"rename with newline in old path", "new.go", "o\nld.go", "?? \"o\\nld.go\" -> new.go"},
		{"plain path", "a.go", "", "?? a.go"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			change := vcs.Change{
				Path: testCase.path, OldPath: testCase.oldPath, Staging: '?', Worktree: '?',
			}
			if got := formatChanges([]vcs.Change{change}); got != testCase.want {
				t.Fatalf("formatChanges() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestDispatchPreSearch_ReadsFacts(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		files     map[string]string
		toolName  string
		toolInput string
		wantFire  bool
	}{
		{
			name:      "a go.work workspace counts as Go",
			files:     map[string]string{"go.work": "go 1.22\n"},
			toolName:  "Grep",
			toolInput: `"pattern":"foo","glob":"*.go"`,
			wantFire:  true,
		},
		{
			name:      "a project with no Go marker stays silent",
			files:     map[string]string{"README.md": "x"},
			toolName:  "Grep",
			toolInput: `"pattern":"foo","glob":"*.go"`,
		},
		{
			name:      "exec_command is not a Codex shell name",
			files:     map[string]string{"go.mod": "module x\n"},
			toolName:  "exec_command",
			toolInput: `"command":"grep -r foo ."`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir, skillsDir := preSearchProjectDir(t, preSearchFixture{hasGoplsSkill: true})
			for name, body := range testCase.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			disp, out := dispatchCapture(Deps{ProjectDir: dir, SkillsDir: skillsDir})
			payload := fmt.Sprintf(
				`{"tool_name":%q,"tool_input":{%s},"session_id":%q}`,
				testCase.toolName, testCase.toolInput, uniqueSessionID(t),
			)

			_ = disp.Dispatch("pre-search", []byte(payload))

			fired := strings.Contains(out.String(), "pre-search gopls reminder")
			if fired != testCase.wantFire {
				t.Errorf("fired = %v, want %v (output %q)", fired, testCase.wantFire, out.String())
			}
		})
	}
}

func TestDispatchPreSearch_CommitMarksTheTurnWithoutGates(t *testing.T) {
	t.Parallel()

	disp, out := dispatchCapture(Deps{ProjectDir: t.TempDir()})
	id := uniqueSessionID(t)
	payload := fmt.Sprintf(
		`{"tool_name":"Bash","tool_input":{"command":"git commit -m x"},"session_id":%q}`,
		id,
	)

	_ = disp.Dispatch("pre-search", []byte(payload))

	if !newSessionTracker(id).TurnHas("edited") {
		t.Error("git commit did not mark the turn edited")
	}
	if out.Len() != 0 {
		t.Errorf("commit-seen wrote output %q, want none", out.String())
	}
}
