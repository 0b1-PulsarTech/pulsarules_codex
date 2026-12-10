package integrate

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func TestRunCleanMerge(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	commitFile(t, fix.mainDir, "main.txt", "main\n")
	featBefore := head(t, fix.featDir)

	out, err := Run(t.Context(), fix.request())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if out.Count != 1 {
		t.Fatalf("count = %d, want 1", out.Count)
	}
	parents := vcstest.Git(t, fix.mainDir, "rev-list", "--parents", "-n", "1", "HEAD")
	if got := len(strings.Fields(parents)); got != 3 {
		t.Fatalf("HEAD has %d fields, want a merge commit with 2 parents: %s", got, parents)
	}
	for _, name := range []string{"feat.txt", "main.txt", "base.txt"} {
		if _, statErr := os.Stat(filepath.Join(fix.mainDir, name)); statErr != nil {
			t.Fatalf("target lacks %s: %v", name, statErr)
		}
	}
	if head(t, fix.featDir) == featBefore {
		t.Fatalf("branch was not rebased onto the target")
	}
}

func TestRunAppliesMessageTemplate(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name     string
		template string
		want     string
	}{
		{name: "default", template: "", want: ":volcano: Merge branch 'feat'"},
		{
			name:     "placeholders",
			template: "land {branch} into {target} ({count})",
			want:     "land feat into main (1)",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			req := fix.request()
			req.Message = testCase.template
			if _, err := Run(t.Context(), req); err != nil {
				t.Fatalf("Run: %v", err)
			}
			got := vcstest.Git(t, fix.mainDir, "log", "-1", "--format=%s")
			if got != testCase.want {
				t.Fatalf("subject = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRunCreatesBackupRefs(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	commitFile(t, fix.mainDir, "main.txt", "main\n")
	mainTip := head(t, fix.mainDir)
	featTip := head(t, fix.featDir)

	out, err := Run(t.Context(), fix.request())
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	want := map[string]string{
		"refs/pulsarules/backup/feat/" + featTip[:12]: featTip,
		"refs/pulsarules/backup/main/" + mainTip[:12]: mainTip,
	}
	if len(out.Backups) != len(want) {
		t.Fatalf("backups = %v, want %d refs", out.Backups, len(want))
	}
	for ref, oid := range want {
		if got := vcstest.Git(t, fix.mainDir, "rev-parse", ref); got != oid {
			t.Fatalf("%s = %s, want %s", ref, got, oid)
		}
	}
}

func TestRunHookRejectionRestoresTarget(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	hook := filepath.Join(fix.mainDir, ".git", "hooks", "commit-msg")
	script := "#!/bin/sh\necho rejected >&2\nexit 1\n"
	//nolint:gosec // A hook must be executable.
	if err := os.WriteFile(hook, []byte(script), 0o700); err != nil {
		t.Fatalf("write hook: %v", err)
	}
	mainTip := head(t, fix.mainDir)

	_, err := Run(t.Context(), fix.request())
	if !errors.Is(err, ErrMergeFailed) {
		t.Fatalf("err = %v, want ErrMergeFailed", err)
	}
	if head(t, fix.mainDir) != mainTip {
		t.Fatalf("target moved despite the rejecting hook")
	}
	if status := vcstest.Git(t, fix.mainDir, "status", "--porcelain"); status != "" {
		t.Fatalf("target dirty: %q", status)
	}
}
