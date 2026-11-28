package ownedfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const codexBody = "# " + Marker + "; re-run install.\nname = \"x\"\n"

func stampedCodex() string { return string(Stamp([]byte(codexBody))) }

func stampedMarkdown() string {
	const markdownBody = "---\nname: x\n---\n<!-- " + Marker + "; re-run install. -->\nbody\n"

	return string(Stamp([]byte(markdownBody)))
}

func TestCheckStamped(t *testing.T) {
	t.Parallel()

	hash := strings.Repeat("a", 64)
	testCases := []struct {
		name    string
		content string
		want    bool
	}{
		{name: "codex first line", content: stampedCodex(), want: true},
		{name: "markdown after frontmatter", content: stampedMarkdown(), want: true},
		{
			name:    "crlf line endings",
			content: strings.ReplaceAll(stampedMarkdown(), "\n", "\r\n"), want: true,
		},
		{name: "marker without hash", content: codexBody},
		{
			name:    "short hash",
			content: "# " + Marker + " sha256=" + hash[:63] + "; x\n",
		},
		{
			name:    "non hex hash",
			content: "# " + Marker + " sha256=" + strings.Repeat("z", 64) + "; x\n",
		},
		{
			name:    "mention in the body",
			content: "---\nname: x\n---\nSkip files with Installed by pulsarules_cli " + hash + "\n",
		},
		{
			name:    "stamped line quoted mid sentence",
			content: "see the line: # " + Marker + " sha256=" + hash + "; x\n",
		},
		{name: "stamped line on a later codex line", content: "name = \"x\"\n" + stampedCodex()},
		{name: "unterminated frontmatter", content: "---\nname: x\n"},
		{name: "empty", content: ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "agent")
			if err := os.WriteFile(path, []byte(testCase.content), 0o600); err != nil {
				t.Fatalf("seed: %v", err)
			}
			exists, ours, err := CheckStamped(path)
			if err != nil || !exists || ours != testCase.want {
				t.Errorf("CheckStamped = %v, %v, %v, want true, %v, nil",
					exists, ours, err, testCase.want)
			}
		})
	}
}

func TestCheckStamped_AbsentAndUnreadable(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if exists, ours, err := CheckStamped(filepath.Join(dir, "none")); err != nil || exists || ours {
		t.Errorf("absent = %v, %v, %v, want false, false, nil", exists, ours, err)
	}
	blocker := filepath.Join(dir, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, _, err := CheckStamped(filepath.Join(blocker, "agent")); err == nil {
		t.Error("CheckStamped under a file must fail")
	}
}

func TestWriteStamped(t *testing.T) {
	t.Parallel()

	mention := "Do not touch " + Marker + " files\n"
	testCases := []struct {
		name         string
		seed         string
		wantOutcome  Outcome
		wantBody     string
		wantBackedUp bool
	}{
		{name: "absent path is written", wantOutcome: written, wantBody: stampedCodex()},
		{
			name:        "stamped occupant is replaced",
			seed:        stampedCodex(),
			wantOutcome: written,
			wantBody:    stampedCodex(),
		},
		{name: "mention is kept", seed: mention, wantOutcome: Kept, wantBody: mention},
		{
			name:        "marker without hash is kept",
			seed:        codexBody,
			wantOutcome: Kept,
			wantBody:    codexBody,
		},
		{
			name: "edited stamped occupant is backed up", seed: stampedCodex() + "mine\n",
			wantOutcome: written, wantBody: stampedCodex(), wantBackedUp: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "nested", "agent.toml")
			if testCase.seed != "" {
				if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
					t.Fatalf("mkdir: %v", err)
				}
				if err := os.WriteFile(path, []byte(testCase.seed), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}
			outcome, ledger, err := WriteStamped(path, []byte(codexBody), 0o600, makeTestDir)
			if err != nil || outcome != testCase.wantOutcome {
				t.Fatalf("WriteStamped = %v, %v, want %v", outcome, err, testCase.wantOutcome)
			}
			if got := readString(t, path); got != testCase.wantBody {
				t.Errorf("body = %q, want %q", got, testCase.wantBody)
			}
			if (len(ledger.BackedUp) == 1) != testCase.wantBackedUp {
				t.Errorf("backed up = %v, want %v", ledger.BackedUp, testCase.wantBackedUp)
			}
		})
	}
}

func TestWriteStamped_ReplacesAReadOnlyOwnedFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "agent.toml")
	if err := os.WriteFile(path, []byte(stampedCodex()), 0o400); err != nil {
		t.Fatalf("seed: %v", err)
	}
	outcome, _, err := WriteStamped(path, []byte(codexBody), 0o600, makeTestDir)
	if err != nil || outcome != written {
		t.Fatalf("WriteStamped = %v, %v, want written", outcome, err)
	}
}

func TestWriteStamped_Failures(t *testing.T) {
	t.Parallel()

	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := t.TempDir()
	blocker := filepath.Join(root, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	readOnly := filepath.Join(root, "readonly")
	if err := os.Mkdir(readOnly, 0o500); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(readOnly, 0o700) })
	testCases := []struct {
		name string
		path string
	}{
		{name: "check fails under a file", path: filepath.Join(blocker, "agent.toml")},
		{name: "mkdir fails", path: filepath.Join(readOnly, "sub", "agent.toml")},
		{name: "write fails", path: filepath.Join(readOnly, "agent.toml")},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			outcome, _, err := WriteStamped(testCase.path, []byte(codexBody), 0o600, makeTestDir)
			if err == nil || outcome != Kept {
				t.Errorf("WriteStamped = %v, %v, want Kept and an error", outcome, err)
			}
		})
	}
}

func TestRemoveStamped(t *testing.T) {
	t.Parallel()

	mention := "Do not touch " + Marker + " files\n"
	testCases := []struct {
		name         string
		seed         string
		wantOutcome  Outcome
		wantExists   bool
		wantBackedUp bool
	}{
		{name: "absent path is kept", wantOutcome: Kept},
		{name: "mention is kept", seed: mention, wantOutcome: Kept, wantExists: true},
		{name: "marker without hash is kept", seed: codexBody, wantOutcome: Kept, wantExists: true},
		{name: "stamped file is removed", seed: stampedCodex(), wantOutcome: Removed},
		{
			name: "edited stamped file is moved aside", seed: stampedCodex() + "mine\n",
			wantOutcome: Removed, wantBackedUp: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "agent.toml")
			if testCase.seed != "" {
				if err := os.WriteFile(path, []byte(testCase.seed), 0o600); err != nil {
					t.Fatalf("seed: %v", err)
				}
			}
			outcome, ledger, err := RemoveStamped(path)
			if err != nil || outcome != testCase.wantOutcome {
				t.Fatalf("RemoveStamped = %v, %v, want %v", outcome, err, testCase.wantOutcome)
			}
			if _, statErr := os.Stat(path); (statErr == nil) != testCase.wantExists {
				t.Errorf("exists = %v, want %v", statErr == nil, testCase.wantExists)
			}
			if (len(ledger.BackedUp) == 1) != testCase.wantBackedUp {
				t.Errorf("backed up = %v, want %v", ledger.BackedUp, testCase.wantBackedUp)
			}
		})
	}
}

func TestRemoveStamped_CheckFails(t *testing.T) {
	t.Parallel()

	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if outcome, _, err := RemoveStamped(filepath.Join(blocker, "agent")); err == nil ||
		outcome != Kept {
		t.Errorf("RemoveStamped = %v, %v, want Kept and an error", outcome, err)
	}
}

func readString(tb testing.TB, path string) string {
	tb.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("read %q: %v", path, err)
	}
	return string(content)
}
