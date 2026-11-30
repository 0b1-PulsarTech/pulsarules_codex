package hook

import (
	"fmt"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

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
