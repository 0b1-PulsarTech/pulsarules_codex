package gate

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/gatecfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/integrate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func runMerge(
	tb testing.TB, fix fixture, rec *recorder, entry gatecfg.Entry, args ...string,
) (string, error) {
	tb.Helper()
	return runMergeRaw(tb, fix, rec, entry, append([]string{"--apply"}, args...)...)
}

func runMergeRaw(
	tb testing.TB, fix fixture, rec *recorder, entry gatecfg.Entry, args ...string,
) (string, error) {
	tb.Helper()
	cmd := &MergeCommand{}
	rest := parse(tb, cmd, append([]string{"--worktree", fix.featDir}, args...)...)
	collab := deps(rec, entry, tb.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	var out bytes.Buffer
	err := cmd.Run(context.Background(), &out, collab, rest)
	return out.String(), err
}

func tip(
	tb testing.TB, dir, ref string,
) string {
	tb.Helper()
	return vcstest.Git(tb, dir, "rev-parse", ref)
}

func backups(tb testing.TB, dir string) string {
	tb.Helper()
	return vcstest.Git(tb, dir, "for-each-ref", "refs/pulsarules/backup")
}

func TestMergeCommand_Run_PassMergesWithTheVolcanoMessage(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	before := tip(t, fix.mainDir, "main")
	out, err := runMerge(t, fix, rec, gatecfg.Entry{}, "feat")
	if err != nil {
		t.Fatalf("Run: %v\n%s", err, out)
	}
	if got := vcstest.Git(
		t,
		fix.mainDir,
		"log",
		"-1",
		"--format=%s",
		"main",
	); got != ":volcano: Merge branch 'feat'" {
		t.Errorf("merge subject = %q", got)
	}
	if parents := strings.Fields(
		vcstest.Git(t, fix.mainDir, "log", "-1", "--format=%P", "main"),
	); len(parents) != 2 ||
		parents[0] != before {
		t.Errorf("parents = %v, want a no-ff merge on %s", parents, before)
	}
	if backups(t, fix.mainDir) == "" {
		t.Error("no backup refs after a merge")
	}
	for _, want := range []string{"verdict: pass", "merged:", "backup:"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if _, statErr := os.Stat(fix.featDir); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("worktree still there after a merge: %v", statErr)
	}
}

func TestMergeCommand_Run_KeepWorktree(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	if out, err := runMerge(t, fix, rec, gatecfg.Entry{}, "--keep-worktree", "feat"); err != nil {
		t.Fatalf("Run: %v\n%s", err, out)
	}
	if _, statErr := os.Stat(fix.featDir); statErr != nil {
		t.Errorf("worktree gone despite --keep-worktree: %v", statErr)
	}
}

func TestMergeCommand_Run_ConfigMessageAndTarget(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	entry := gatecfg.Entry{Merge: gatecfg.MergeEntry{Message: "Merge {branch} into {target}"}}
	if out, err := runMerge(t, fix, rec, entry, "--into", "main", "feat"); err != nil {
		t.Fatalf("Run: %v\n%s", err, out)
	}
	if got := vcstest.Git(
		t,
		fix.mainDir,
		"log",
		"-1",
		"--format=%s",
		"main",
	); got != "Merge feat into main" {
		t.Errorf("merge subject = %q", got)
	}
}

func TestMergeCommand_Run_RefusalsMoveNothing(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name        string
		result      report.Report
		args        []string
		wantErr     error
		wantBackups bool
	}{
		{
			name:        "a failing gate",
			result:      failing(),
			args:        []string{"feat"},
			wantErr:     command.ErrFindings,
			wantBackups: true,
		},
		{
			name:        "a gate that could not judge",
			result:      incomplete(),
			args:        []string{"feat"},
			wantErr:     command.ErrUnjudged,
			wantBackups: true,
		},
		{name: "no branch named", result: passing(), wantErr: command.ErrUsage},
		{
			name:    "two branches named",
			result:  passing(),
			args:    []string{"feat", "other"},
			wantErr: command.ErrUsage,
		},
		{
			name:    "a branch the worktree is not on",
			result:  passing(),
			args:    []string{"other"},
			wantErr: command.ErrUsage,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{result: testCase.result}
			mainBefore, featBefore := tip(t, fix.mainDir, "main"), tip(t, fix.mainDir, "feat")
			_, err := runMerge(t, fix, rec, gatecfg.Entry{}, testCase.args...)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if tip(t, fix.mainDir, "main") != mainBefore ||
				tip(t, fix.mainDir, "feat") != featBefore {
				t.Error("a refused merge moved a ref")
			}
			if hasBackups := backups(t, fix.mainDir) != ""; hasBackups != testCase.wantBackups {
				t.Errorf("backup refs present = %v, want %v", hasBackups, testCase.wantBackups)
			}
			if _, statErr := os.Stat(fix.featDir); statErr != nil {
				t.Errorf("a refused merge removed the worktree: %v", statErr)
			}
		})
	}
}

func TestMergeCommand_Run_NoConfigFileMerges(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	cmd := &MergeCommand{}
	rest := parse(t, cmd, "--worktree", fix.featDir, "--apply", "feat")
	collab := deps(rec, gatecfg.Entry{}, t.TempDir())
	collab.OpenRepository = openAt(fix.featDir)
	collab.LoadConfig = realLoad(t.TempDir())
	var out bytes.Buffer
	if err := cmd.Run(context.Background(), &out, collab, rest); err != nil {
		t.Fatalf("Run with no config file: %v\n%s", err, out.String())
	}
	if rec.called != 1 {
		t.Errorf("runs = %d, want 1", rec.called)
	}
}

func renamedLibraryGate(featDir string) func(*recorder) report.Report {
	return func(*recorder) report.Report {
		lib, libErr := os.ReadFile(filepath.Join(featDir, "lib.txt"))
		uses, usesErr := os.ReadFile(filepath.Join(featDir, "uses.txt"))
		stale := libErr == nil && usesErr == nil &&
			strings.Contains(string(uses), "Old") && !strings.Contains(string(lib), "func Old")
		if stale {
			return failing()
		}
		return passing()
	}
}

func TestMergeCommand_Run_GatesTheRebasedTip(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	commitFile(t, fix.featDir, "uses.txt", "call Old\n")
	commitFile(t, fix.mainDir, "lib.txt", "func New\n")
	rec := &recorder{result: passing(), decide: renamedLibraryGate(fix.featDir)}
	mainBefore, featBefore := tip(t, fix.mainDir, "main"), tip(t, fix.mainDir, "feat")
	out, err := runMerge(t, fix, rec, gatecfg.Entry{}, "feat")
	if !errors.Is(err, command.ErrFindings) {
		t.Fatalf("err = %v, want findings\n%s", err, out)
	}
	if tip(t, fix.mainDir, "main") != mainBefore {
		t.Error("a refused merge moved the target")
	}
	if tip(t, fix.mainDir, "feat") == featBefore {
		t.Error("the branch was not rebased before the gate")
	}
	if backups(t, fix.mainDir) == "" || !strings.Contains(out, "backup:") {
		t.Errorf("want backup refs kept and printed, got %q", out)
	}
}

func TestMergeCommand_Run_DryByDefault(t *testing.T) {
	t.Parallel()
	for _, args := range [][]string{{"feat"}, {"--dry-run", "feat"}} {
		fix := newFixture(t)
		rec := &recorder{result: passing()}
		mainBefore, featBefore := tip(t, fix.mainDir, "main"), tip(t, fix.mainDir, "feat")
		out, err := runMergeRaw(t, fix, rec, gatecfg.Entry{}, args...)
		if err != nil {
			t.Fatalf("Run %v: %v\n%s", args, err, out)
		}
		for _, want := range []string{"governance", "rebase feat onto main", "merge --no-ff"} {
			if !strings.Contains(out, want) {
				t.Errorf("plan lacks %q:\n%s", want, out)
			}
		}
		if rec.called != 0 || tip(t, fix.mainDir, "main") != mainBefore ||
			tip(t, fix.mainDir, "feat") != featBefore || backups(t, fix.mainDir) != "" {
			t.Errorf("a dry run acted: gate runs %d", rec.called)
		}
	}
}

func TestMergeCommand_Run_ApplyAndDryRunConflict(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	rec := &recorder{result: passing()}
	_, err := runMergeRaw(t, fix, rec, gatecfg.Entry{}, "--apply", "--dry-run", "feat")
	if !errors.Is(err, command.ErrUsage) || rec.called != 0 {
		t.Errorf("err = %v, runs = %d, want a usage error and no run", err, rec.called)
	}
}

func TestMergeCommand_Run_PreflightRefusesBeforeTheGate(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name    string
		prepare func(fix fixture)
		args    []string
		wantErr error
	}{
		{
			name: "a dirty branch tree",
			prepare: func(fix fixture) {
				writeUntracked(t, fix.featDir, "scratch.txt")
			},
			wantErr: integrate.ErrDirty,
		},
		{
			name: "a dirty target tree",
			prepare: func(fix fixture) {
				writeUntracked(t, fix.mainDir, "scratch.txt")
			},
			wantErr: integrate.ErrDirty,
		},
		{
			name: "a target that is not checked out",
			prepare: func(fix fixture) {
				vcstest.Git(t, fix.mainDir, "branch", "side")
			},
			args:    []string{"--into", "side"},
			wantErr: integrate.ErrNotCheckedOut,
		},
		{
			name:    "a missing target",
			args:    []string{"--into", "nosuch"},
			wantErr: command.ErrUnjudged,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			if testCase.prepare != nil {
				testCase.prepare(fix)
			}
			rec := &recorder{result: passing()}
			args := append(testCase.args, "feat")
			for _, flagArgs := range [][]string{{"--apply"}, {}} {
				_, err := runMergeRaw(t, fix, rec, gatecfg.Entry{}, append(flagArgs, args...)...)
				if !errors.Is(err, testCase.wantErr) || rec.called != 0 {
					t.Errorf("%v: err = %v, runs = %d, want %v and no run",
						flagArgs, err, rec.called, testCase.wantErr)
				}
			}
		})
	}
}

func writeUntracked(tb testing.TB, dir, name string) {
	tb.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte("x\n"), 0o600); err != nil {
		tb.Fatalf("write %s: %v", name, err)
	}
}

func TestMergeCommand_Run_PrintShowsTheMergePlanAndRunsNothing(t *testing.T) {
	t.Parallel()
	fix := newFixture(t)
	if err := os.WriteFile(filepath.Join(fix.featDir, "dirty.txt"), nil, 0o600); err != nil {
		t.Fatalf("dirty the worktree: %v", err)
	}
	entry := gatecfg.Entry{Merge: gatecfg.MergeEntry{Strategy: "rebase"}}
	entry.MarkLayer(gatecfg.LayerPrivate)
	rec := &recorder{}
	before := tip(t, fix.mainDir, "main")

	out, err := runMergeRaw(t, fix, rec, entry, "--print", "--into", "main", "feat")
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	root, err := filepath.EvalSymlinks(fix.featDir)
	if err != nil {
		t.Fatalf("resolve the root: %v", err)
	}
	got := strings.ReplaceAll(out, root, "<root>")
	if want := golden(t, "print_merge.txt"); got != want {
		t.Errorf("output =\n%s\nwant\n%s", got, want)
	}
	if rec.called != 0 || tip(t, fix.mainDir, "main") != before || backups(t, fix.mainDir) != "" {
		t.Errorf("runs = %d, main moved or backups written by a printed plan", rec.called)
	}
}

func TestMergeCommand_Run_PrintRefusals(t *testing.T) {
	t.Parallel()
	testCases := []struct {
		name string
		args []string
	}{
		{name: "print with apply", args: []string{"--print", "--apply", "feat"}},
		{name: "a format without print", args: []string{"--format", "json", "feat"}},
		{name: "an unknown format", args: []string{"--print", "--format", "yaml", "feat"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			fix := newFixture(t)
			rec := &recorder{}
			_, err := runMergeRaw(t, fix, rec, gatecfg.Entry{}, testCase.args...)
			if !errors.Is(err, command.ErrUsage) || rec.called != 0 {
				t.Errorf("err = %v, runs = %d, want a usage error and no run", err, rec.called)
			}
		})
	}
}
