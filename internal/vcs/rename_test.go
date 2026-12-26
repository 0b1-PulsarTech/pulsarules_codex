package vcs

import (
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

func stageRename(t *testing.T, dir, newPath, newContent string) {
	t.Helper()
	mustRemove(t, dir, "old.go")
	vcstest.Git(t, dir, "add", "old.go")
	writeFile(t, dir, newPath, newContent)
	vcstest.Git(t, dir, "add", newPath)
}

func TestStagedRenames_ExactMatch(t *testing.T) {
	t.Parallel()

	body := "line one\nline two\nline three\n"
	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "initial", map[string]string{"old.go": body})
	stageRename(t, dir, "new.go", body)

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	renames, err := repo.StagedRenames(90)
	if err != nil {
		t.Fatalf("StagedRenames: %v", err)
	}
	if len(renames) != 1 {
		t.Fatalf("StagedRenames() = %+v, want exactly one pair", renames)
	}
	got := renames[0]
	if got.OldPath != "old.go" || got.NewPath != "new.go" {
		t.Fatalf("rename = %+v, want old.go -> new.go", got)
	}
	if got.Score != 100 {
		t.Fatalf("Score = %d, want 100", got.Score)
	}
}

func TestStagedRenames_PartialMatch(t *testing.T) {
	t.Parallel()

	originalFourLines := "a\nb\nc\nd\n"
	changedSharingThreeOfFourLines := "a\nb\nc\nz\n"
	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "initial", map[string]string{"old.go": originalFourLines})
	stageRename(t, dir, "new.go", changedSharingThreeOfFourLines)

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	testCases := []struct {
		name     string
		minScore int
		wantAny  bool
	}{
		{"at threshold matches", 75, true},
		{"below threshold matches", 50, true},
		{"above the actual score excludes it", 90, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			renames, renameErr := repo.StagedRenames(testCase.minScore)
			if renameErr != nil {
				t.Fatalf("StagedRenames: %v", renameErr)
			}
			if got := len(renames) > 0; got != testCase.wantAny {
				t.Fatalf("StagedRenames(%d) = %+v, want present=%v",
					testCase.minScore, renames, testCase.wantAny)
			}
			if testCase.wantAny && renames[0].Score < 70 {
				t.Fatalf("Score = %d, want roughly 75", renames[0].Score)
			}
		})
	}
}

func TestStagedRenames_UnrelatedFilesNotPaired(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "initial", map[string]string{
		"old.go": "alpha\nbeta\ngamma\ndelta\n",
	})
	stageRename(t, dir, "unrelated.go", "one\ntwo\nthree\nfour\n")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	renames, err := repo.StagedRenames(50)
	if err != nil {
		t.Fatalf("StagedRenames: %v", err)
	}
	if len(renames) != 0 {
		t.Fatalf("StagedRenames() = %+v, want no pairs for unrelated content", renames)
	}
}

func TestStagedRenames_NoStagedChanges(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "initial", map[string]string{"a.go": "package a\n"})

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	renames, err := repo.StagedRenames(50)
	if err != nil {
		t.Fatalf("StagedRenames: %v", err)
	}
	if renames != nil {
		t.Fatalf("StagedRenames() = %+v, want nil", renames)
	}
}

func TestStagedRenames_EmptyRepository(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	renames, err := repo.StagedRenames(50)
	if err != nil {
		t.Fatalf("StagedRenames: %v", err)
	}
	if renames != nil {
		t.Fatalf("StagedRenames() = %+v, want nil on an empty repository", renames)
	}
}

func TestStagedRenames_UserDiffConfig(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		config [][]string
		oldDir string
		newDir string
	}{
		{
			"color always",
			[][]string{{"color.diff", "always"}, {"color.ui", "always"}},
			"conf",
			"deploy",
		},
		{"external diff", [][]string{{"diff.external", "false"}}, "conf", "deploy"},
		{"textconv", [][]string{{"diff.strip.textconv", "true"}}, "conf", "deploy"},
		{"quoted non-ascii path", nil, "conf", "d\u00e9ploy"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			dir := t.TempDir()
			initRepo(t, dir)
			for _, pair := range testCase.config {
				vcstest.Git(t, dir, "config", pair[0], pair[1])
			}
			body := "name: a\nport: 80\nhost: x\n"
			writeAndCommit(t, dir, "initial", map[string]string{
				".gitattributes":            "*.yaml diff=strip\n",
				testCase.oldDir + "/a.yaml": body,
			})
			vcstest.Git(t, dir, "rm", "-q", testCase.oldDir+"/a.yaml")
			writeFile(t, dir, testCase.newDir+"/a.yaml", "name: a\nport: 6666\nhost: x\n")
			vcstest.Git(t, dir, "add", "-A")

			repo, err := Open(dir)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			renames, err := repo.StagedRenames(1)
			if err != nil {
				t.Fatalf("StagedRenames: %v", err)
			}
			want := Rename{
				OldPath: testCase.oldDir + "/a.yaml", NewPath: testCase.newDir + "/a.yaml",
			}
			if len(renames) != 1 || renames[0].OldPath != want.OldPath ||
				renames[0].NewPath != want.NewPath || renames[0].Score >= 100 {
				t.Fatalf("StagedRenames() = %+v, want one partial pair %+v", renames, want)
			}
		})
	}
}

func TestParseNameStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		fields []string
		want   []Rename
	}{
		{"empty", []string{""}, nil},
		{"modify then rename", []string{"M", "a", "R090", "b", "c", ""}, []Rename{{"b", "c", 90}}},
		{"copy is not a rename", []string{"C100", "a", "b", ""}, nil},
		{"truncated rename", []string{"R090", "b"}, nil},
		{"bad score", []string{"Rxx", "b", "c"}, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := parseNameStatus(testCase.fields)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf(
					"parseNameStatus(%q) = %+v, want %+v", testCase.fields, got, testCase.want,
				)
			}
		})
	}
}

func TestParseNumstat(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		fields []string
		want   []NumstatEntry
	}{
		{name: "no output"},
		{
			name:   "plain edit",
			fields: []string{"3\t1\tmain.go", ""},
			want:   []NumstatEntry{{Path: "main.go", Added: 3, Deleted: 1}},
		},
		{
			name:   "binary counts nothing",
			fields: []string{"-\t-\tlogo.png", ""},
			want:   []NumstatEntry{{Path: "logo.png", Binary: true}},
		},
		{
			name:   "rename carries both paths",
			fields: []string{"0\t0\t", "old.go", "new.go", "2\t0\tz.go", ""},
			want: []NumstatEntry{
				{Path: "new.go", OldPath: "old.go"},
				{Path: "z.go", Added: 2},
			},
		},
		{
			name:   "truncated rename is dropped",
			fields: []string{"0\t0\t", "old.go"},
		},
		{
			name:   "a field with one tab is skipped",
			fields: []string{"5\tnope", "4\t0\tok.go"},
			want:   []NumstatEntry{{Path: "ok.go", Added: 4}},
		},
		{
			name:   "malformed counts are skipped",
			fields: []string{"x\ty\tmain.go", "nonsense", "4\t0\tok.go"},
			want:   []NumstatEntry{{Path: "ok.go", Added: 4}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := parseNumstat(testCase.fields)
			if !reflect.DeepEqual(got, testCase.want) {
				t.Fatalf("parseNumstat() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestStagedNumstat(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "initial", map[string]string{"keep.go": "one\ntwo\n"})
	writeFile(t, dir, "keep.go", "one\ntwo\nthree\nfour\n")
	writeFile(t, dir, "fresh.go", strings.Repeat("x\n", 5))
	writeFile(t, dir, "unstaged.go", "never added\n")
	vcstest.Git(t, dir, "add", "keep.go", "fresh.go")

	repo, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := repo.StagedNumstat()
	if err != nil {
		t.Fatalf("StagedNumstat: %v", err)
	}
	want := []NumstatEntry{
		{Path: "fresh.go", Added: 5},
		{Path: "keep.go", Added: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("StagedNumstat() = %+v, want %+v", got, want)
	}
}

func TestStagedNumstat_NotARepository(t *testing.T) {
	t.Parallel()

	repo := &Repository{root: t.TempDir()}
	if _, err := repo.StagedNumstat(); err == nil {
		t.Fatal("StagedNumstat() err = nil, want a read failure")
	}
}

func mergeInProgress(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	initRepo(t, dir)
	writeAndCommit(t, dir, "initial", map[string]string{"keep.go": "one\n"})
	vcstest.Git(t, dir, "checkout", "-q", "-b", "topic")
	writeAndCommit(t, dir, "topic work", map[string]string{"topic.go": "a\nb\n"})
	vcstest.Git(t, dir, "checkout", "-q", "-")
	vcstest.Git(t, dir, "merge", "--no-ff", "--no-commit", "topic")
	return dir
}

func TestIsMerging(t *testing.T) {
	t.Parallel()

	plain := t.TempDir()
	initRepo(t, plain)
	writeAndCommit(t, plain, "initial", map[string]string{"keep.go": "one\n"})
	merging := mergeInProgress(t)
	linked := filepath.Join(t.TempDir(), "wt")
	vcstest.Git(t, merging, "worktree", "add", "-q", "-b", "side", linked)
	vcstest.Git(t, linked, "merge", "--no-ff", "--no-commit", "topic")

	testCases := []struct {
		name string
		dir  string
		want bool
	}{
		{name: "plain repository", dir: plain},
		{name: "merge in progress", dir: merging, want: true},
		{name: "merge in a linked worktree", dir: linked, want: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo, err := Open(testCase.dir)
			if err != nil {
				t.Fatalf("Open: %v", err)
			}
			got, err := repo.IsMerging()
			if err != nil || got != testCase.want {
				t.Fatalf("IsMerging() = %v, %v, want %v", got, err, testCase.want)
			}
		})
	}
}

func TestIsMerging_NotARepository(t *testing.T) {
	t.Parallel()

	repo := &Repository{root: t.TempDir()}
	if _, err := repo.IsMerging(); err == nil {
		t.Fatal("IsMerging() err = nil, want a read failure")
	}
}
