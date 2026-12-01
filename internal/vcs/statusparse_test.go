package vcs

import (
	"slices"
	"testing"
)

func TestParseStatus(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		raw  string
		want []Change
	}{
		{"empty status", "", nil},
		{
			"space",
			" M my dir/a b.go\x00",
			[]Change{{Path: "my dir/a b.go", Staging: ' ', Worktree: 'M', Extension: ".go"}},
		},
		{
			"tab",
			"?? a\tb.go\x00",
			[]Change{{Path: "a\tb.go", Staging: '?', Worktree: '?', Extension: ".go"}},
		},
		{
			"non-ascii",
			" M conf/\u00e9.yaml\x00",
			[]Change{{Path: "conf/\u00e9.yaml", Staging: ' ', Worktree: 'M', Extension: ".yaml"}},
		},
		{
			"quote",
			" M \"q\".go\x00",
			[]Change{{Path: "\"q\".go", Staging: ' ', Worktree: 'M', Extension: ".go"}},
		},
		{
			"arrow in name",
			"?? a -> b.go\x00",
			[]Change{{Path: "a -> b.go", Staging: '?', Worktree: '?', Extension: ".go"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertParsed(t, testCase.raw, testCase.want)
		})
	}
}

func TestParseStatus_Pairs(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		raw  string
		want []Change
	}{
		{
			"rename is new then old",
			"R  new -> x.go\x00old -> y.go\x00 M z.go\x00",
			[]Change{
				{
					Path: "new -> x.go", OldPath: "old -> y.go", Staging: 'R', Worktree: ' ',
					Extension: ".go", Staged: true,
				},
				{Path: "z.go", Staging: ' ', Worktree: 'M', Extension: ".go"},
			},
		},
		{
			"R or C inside a path is not a pair",
			"?? README.md\x00?? Cfg.go\x00 M z.go\x00",
			[]Change{
				{Path: "README.md", Staging: '?', Worktree: '?', Extension: ".md"},
				{Path: "Cfg.go", Staging: '?', Worktree: '?', Extension: ".go"},
				{Path: "z.go", Staging: ' ', Worktree: 'M', Extension: ".go"},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertParsed(t, testCase.raw, testCase.want)
		})
	}
}

func TestParseStatus_Variants(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		raw  string
		want []Change
	}{
		{
			"staged test file with upper-case extension",
			"A  x_test.go\x00M  Y.GO\x00",
			[]Change{
				{
					Path:      "x_test.go",
					Staging:   'A',
					Worktree:  ' ',
					Extension: ".go",
					Staged:    true,
				},
				{Path: "Y.GO", Staging: 'M', Worktree: ' ', Extension: ".go", Staged: true},
			},
		},
		{
			"copy in worktree column",
			" C copy.go\x00src.go\x00",
			[]Change{
				{
					Path:      "copy.go",
					OldPath:   "src.go",
					Staging:   ' ',
					Worktree:  'C',
					Extension: ".go",
				},
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			assertParsed(t, testCase.raw, testCase.want)
		})
	}
}

func assertParsed(t *testing.T, raw string, want []Change) {
	t.Helper()
	got := parseStatus(raw).Changes
	if !slices.Equal(got, want) {
		t.Fatalf("changes = %+v, want %+v", got, want)
	}
}

func TestParseChangedLines(t *testing.T) {
	t.Parallel()

	diff := "diff --git a/acme.go b/acme.go\n" +
		"--- a/acme.go\n+++ b/acme.go\n" +
		"@@ -3,0 +4,2 @@ func x()\n" +
		"@@ -10 +12 @@\n" +
		"@@ -20,2 +21,0 @@\n" +
		"diff --git a/gone.go b/gone.go\n--- a/gone.go\n+++ /dev/null\n@@ -1,3 +0,0 @@\n" +
		"diff --git a/only_deleted.go b/only_deleted.go\n" +
		"--- a/only_deleted.go\n+++ b/only_deleted.go\n@@ -5,2 +4,0 @@\n"
	changed := parseChangedLines(diff)

	testCases := []struct {
		name string
		file string
		line int
		want bool
	}{
		{"first added range start", "acme.go", 4, true},
		{"first added range end", "acme.go", 5, true},
		{"between ranges", "acme.go", 6, false},
		{"single line hunk", "acme.go", 12, true},
		{"a pure deletion adds no line", "acme.go", 21, false},
		{"file level finding stays", "acme.go", 0, true},
		{"untouched file is kept", "other.go", 9, true},
		{"deleted file is kept", "gone.go", 2, true},
		{"file with only deletions drops located findings", "only_deleted.go", 4, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := changed.Keeps(testCase.file, testCase.line); got != testCase.want {
				t.Fatalf("Keeps(%q, %d) = %v, want %v",
					testCase.file, testCase.line, got, testCase.want)
			}
		})
	}
}

func TestRepository_ChangedLines(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	initRepo(t, dir)
	empty, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := empty.ChangedLines()
	if err != nil || got == nil || len(got) != 0 {
		t.Fatalf("empty repo ChangedLines() = %v, %v, want an empty set", got, err)
	}

	writeAndCommit(t, dir, "first", map[string]string{"acme.txt": "a\nb\nc\nd\ne\n"})
	writeFile(t, dir, "acme.txt", "a\nB\nc\nd\ne\nf\n")
	got, err = empty.ChangedLines()
	if err != nil {
		t.Fatalf("ChangedLines: %v", err)
	}
	testCases := []struct {
		line int
		want bool
	}{{1, false}, {2, true}, {3, false}, {6, true}}
	for _, testCase := range testCases {
		if keeps := got.Keeps("acme.txt", testCase.line); keeps != testCase.want {
			t.Errorf("Keeps(acme.txt, %d) = %v, want %v", testCase.line, keeps, testCase.want)
		}
	}
}
