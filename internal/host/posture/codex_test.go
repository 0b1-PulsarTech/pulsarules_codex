package posture

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReader_Codex(t *testing.T) {
	t.Parallel()

	testCases := []blockedCase{
		{
			name:   "broken markers",
			files:  map[string]string{".codex/AGENTS.md": "a\n<!-- pulsarules:posture begin -->\n"},
			want:   []string{"codex blocked"},
			detail: "pulsarules:posture end",
		},
		{
			name:   "an override hides the file",
			files:  map[string]string{".codex/AGENTS.override.md": "other\n"},
			want:   []string{"codex blocked"},
			detail: "AGENTS.override.md",
		},
		{
			name:  "a blank override hides nothing",
			files: map[string]string{".codex/AGENTS.override.md": " \n"},
			want:  []string{"codex write"},
		},
		{
			name:   "a file with no write permission",
			files:  map[string]string{".codex/AGENTS.md": "a\n"},
			lock:   ".codex/AGENTS.md",
			want:   []string{"codex blocked"},
			detail: "read-only",
		},
		{
			name:  "your own text already says it",
			files: map[string]string{".codex/AGENTS.md": "x\n" + text},
			want:  []string{"codex present"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			checkBlocked(t, testCase)
		})
	}
}

func TestReader_CodexFileSharedWithClaude(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		memory string
		want   bool
	}{
		{name: "a file claude never reads alone"},
		{name: "a file claude imports", memory: "@AGENTS.md\n", want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := presentFor(t, HostClaude, map[string]string{
				".claude/CLAUDE.md": testCase.memory, ".claude/AGENTS.md": "a\n",
				".codex/AGENTS.md": "-> ../.claude/AGENTS.md",
			})
			if got != testCase.want {
				t.Errorf("present = %t, want %t", got, testCase.want)
			}
		})
	}
}

func TestApplyCodex_RoundTrip(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
		want  map[string]string
	}{
		{name: "ending in a newline", files: map[string]string{".codex/AGENTS.md": "a\n"}},
		{name: "no newline", files: map[string]string{".codex/AGENTS.md": "a"}},
		{name: "crlf", files: map[string]string{".codex/AGENTS.md": "a\r\nb\r\n"}},
		{name: "an empty file", files: map[string]string{".codex/AGENTS.md": ""}},
		{
			name: "a linked file",
			files: map[string]string{
				"dots/codex.md":    "a\n",
				".codex/AGENTS.md": "-> ../dots/codex.md",
			},
		},
		{
			name:  "a link to a file nobody wrote yet",
			files: map[string]string{"dots/keep": "", ".codex/AGENTS.md": "-> ../dots/new.md"},
			want: map[string]string{
				"dots/keep": "", ".codex/AGENTS.md": "-> ../dots/new.md",
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			want := testCase.want
			if want == nil {
				want = testCase.files
			}
			if got := checkRoundTrip(t, testCase.files); !sameTree(got, want) {
				t.Errorf("tree = %q, want %q", got, want)
			}
		})
	}
}

func TestApplyCodex_FailedWriteKeepsTheText(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	seed(t, root, map[string]string{".codex/AGENTS.md": "mine\n"})
	dir := filepath.Join(root, ".codex")
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o750) })
	homes := Homes{User: root, Codex: dir}
	_, _, err := Apply(Plan(homes, text, IntentWrite), text)
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("err = %v, want a permission error", err)
	}
	if got := treeOf(t, root)[".codex/AGENTS.md"]; got != "mine\n" {
		t.Errorf("file = %q, want it untouched", got)
	}
}

func TestApplyCodex_EditedBlockIsCopied(t *testing.T) {
	t.Parallel()

	for _, intent := range []Intent{IntentWrite, IntentRemove} {
		t.Run(string(intent), func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			const edited = "a\n\n<!-- pulsarules:posture begin -->\nmy note\n<!-- pulsarules:posture end -->\n"
			seed(t, root, map[string]string{".codex/AGENTS.md": edited})
			homes := Homes{User: root, Codex: filepath.Join(root, ".codex")}
			_, ledger, err := Apply(Plan(homes, text, intent), text)
			if err != nil || len(ledger.BackedUp) != 1 {
				t.Fatalf("Apply = %q, %v, want one backup", ledger.BackedUp, err)
			}
			if got := treeOf(t, root)[".codex/AGENTS.md.pulsarules-backup"]; got != edited {
				t.Errorf("backup = %q, want %q", got, edited)
			}
		})
	}
}

func TestReader_CodexCutsALongFile(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		size  int
		isCut bool
	}{
		{name: "a file that fits", size: 100},
		{name: "a file past the limit with our block", size: 32700, isCut: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			root := t.TempDir()
			mine := strings.Repeat("a", testCase.size) + "\n"
			seed(t, root, map[string]string{".codex/AGENTS.md": mine})
			homes := Homes{User: root, Codex: filepath.Join(root, ".codex")}
			for _, want := range []Action{ActionWrite, ActionNone} {
				steps := apply(t, homes, IntentWrite)
				if len(steps) != 1 || steps[0].Action != want {
					t.Fatalf("steps = %q, want codex %s", actionsOf(steps), want)
				}
				if got := strings.Contains(steps[0].Detail, "32768"); got != testCase.isCut {
					t.Errorf("detail = %q, want a warning %t", steps[0].Detail, testCase.isCut)
				}
			}
			if got := treeOf(t, root)[".codex/AGENTS.md"]; !strings.HasPrefix(got, mine) {
				t.Errorf("file lost text of yours: %d bytes", len(got))
			}
		})
	}
}
