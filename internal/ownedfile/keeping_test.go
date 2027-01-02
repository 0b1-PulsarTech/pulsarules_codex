package ownedfile

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	testSeed = "Describe the project here.\n"
	testHead = "# T\n\n<!-- " + Marker + " -->\n\n"
)

func testPage() string { return testHead + testBegin + "\n" + testEnd + "\n\n## Standards\n" }

func testKeeping() Keeping {
	return Keeping{
		Region: testRegion(), Retired: []byte(testSeed), Mode: 0o600,
		Adopt: func(old []byte) []byte {
			_, after, found := bytes.Cut(old, []byte("## Mine\n"))
			if !found {
				return nil
			}
			return after
		},
	}
}

func stamped(inside string) string {
	emptied := Stamp([]byte(testPage()))
	page, err := testRegion().Replace(emptied, []byte(inside))
	if err != nil {
		panic(err)
	}
	return string(page)
}

func keptFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "AGENTS.md")
	if content == "" {
		return path
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return path
}

func contentOf(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(raw)
}

type keptCase struct {
	name        string
	seed        string
	want        string
	wantBackup  string
	wantOutcome Outcome
	wantErr     error
}

func checkKept(t *testing.T, path string, testCase keptCase, outcome Outcome, err error) {
	t.Helper()
	if !errors.Is(err, testCase.wantErr) {
		t.Fatalf("err = %v, want %v", err, testCase.wantErr)
	}
	if outcome != testCase.wantOutcome {
		t.Errorf("outcome = %v, want %v", outcome, testCase.wantOutcome)
	}
	if got := contentOf(t, path); got != testCase.want {
		t.Errorf("file = %q, want %q", got, testCase.want)
	}
	if got := contentOf(t, path+BackupSuffix); got != testCase.wantBackup {
		t.Errorf("backup = %q, want %q", got, testCase.wantBackup)
	}
}

func TestWriteKeeping(t *testing.T) {
	t.Parallel()

	crlf := "line one\r\n\r\nline two\r\n"
	quoted := "```\n  " + testBegin + "\n```\nthe words " + Marker + "\n"
	outsideEdit := stamped("mine\n") + "my extra line\n"
	legacyEdit := string(Stamp([]byte(testHead+"## What this repo is\n"))) + "## Mine\nkeep me\n"
	hashless := testHead + "## Mine\nkeep me\n"
	foreign := "# mine\n\n" + testBegin + "\n" + Marker + "\n" + testEnd + "\nmy text\n"
	alone := testBegin + "\nmine\n" + testEnd + "\n"
	noEnd := testHead + testBegin + "\nmine\n"
	twice := stamped("mine\n") + testBegin + "\n"
	testCases := []keptCase{
		{name: "a fresh file has an empty section", want: stamped(""), wantOutcome: written},
		{
			name:        "the retired text in crlf is emptied",
			seed:        stamped(strings.ReplaceAll(testSeed, "\n", "\r\n")),
			want:        stamped(""),
			wantOutcome: written,
		},
		{
			name:        "the retired text is emptied",
			seed:        stamped(testSeed),
			want:        stamped(""),
			wantOutcome: written,
		},
		{
			name:        "an edited section stays without a backup",
			seed:        stamped("mine\n"),
			want:        stamped("mine\n"),
			wantOutcome: written,
		},
		{
			name:        "a crlf section stays byte for byte",
			seed:        stamped(crlf),
			want:        stamped(crlf),
			wantOutcome: written,
		},
		{
			name:        "a section quoting a marker stays",
			seed:        stamped(quoted),
			want:        stamped(quoted),
			wantOutcome: written,
		},
		{
			name:        "text outside the section is backed up",
			seed:        outsideEdit,
			want:        stamped("mine\n"),
			wantBackup:  outsideEdit,
			wantOutcome: written,
		},
		{
			name:        "an untouched old file gets an empty section",
			seed:        string(Stamp([]byte(testHead + "old\n"))),
			want:        stamped(""),
			wantOutcome: written,
		},
		{
			name:        "an edited old file is adopted and backed up",
			seed:        legacyEdit,
			want:        stamped("keep me\n"),
			wantBackup:  legacyEdit,
			wantOutcome: written,
		},
		{
			name:        "a file without a hash is backed up",
			seed:        hashless,
			want:        stamped("keep me\n"),
			wantBackup:  hashless,
			wantOutcome: written,
		},
		{
			name:        "a file holding only the section is ours",
			seed:        alone,
			want:        stamped("mine\n"),
			wantOutcome: written,
		},
		{name: "a user file is kept", seed: "# my own\n", want: "# my own\n", wantOutcome: Kept},
		{
			name:        "a marker inside the section does not make it ours",
			seed:        foreign,
			want:        foreign,
			wantOutcome: Kept,
		},
		{
			name:        "a missing end is refused",
			seed:        noEnd,
			want:        noEnd,
			wantOutcome: Kept,
			wantErr:     ErrBrokenRegion,
		},
		{
			name:        "a second begin is refused",
			seed:        twice,
			want:        twice,
			wantOutcome: Kept,
			wantErr:     ErrBrokenRegion,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := keptFile(t, testCase.seed)
			outcome, _, err := WriteKeeping(path, []byte(testPage()), testKeeping())
			checkKept(t, path, testCase, outcome, err)
		})
	}
}

func TestWriteKeeping_RefusesAdoptedMarkers(t *testing.T) {
	t.Parallel()

	seed := testHead + "old\n"
	path := keptFile(t, seed)
	keep := testKeeping()
	keep.Adopt = func([]byte) []byte { return []byte(testEnd + "\n") }
	outcome, _, err := WriteKeeping(path, []byte(testPage()), keep)
	checkKept(
		t,
		path,
		keptCase{want: seed, wantOutcome: Kept, wantErr: ErrBrokenRegion},
		outcome,
		err,
	)
}

func TestWriteKeeping_SecondInstallAddsNoBackup(t *testing.T) {
	t.Parallel()

	path := keptFile(t, stamped("mine\n")+"extra\n")
	for range 3 {
		if _, _, err := WriteKeeping(path, []byte(testPage()), testKeeping()); err != nil {
			t.Fatalf("WriteKeeping: %v", err)
		}
	}
	if got := contentOf(t, path+BackupSuffix+".1"); got != "" {
		t.Errorf("second backup = %q, want none", got)
	}
}

func TestWriteKeeping_BackupNoteSaysWhatToMove(t *testing.T) {
	t.Parallel()

	old := stamped("mine\n") + "outside\n"
	written, removed := keptFile(t, old), keptFile(t, old)
	_, wrote, writeErr := WriteKeeping(written, []byte(testPage()), testKeeping())
	_, took, removeErr := RemoveKeeping(removed, testKeeping())
	if writeErr != nil || removeErr != nil {
		t.Fatalf("WriteKeeping: %v, RemoveKeeping: %v", writeErr, removeErr)
	}
	note := func(path, next string) string {
		return "your text outside the project section left " + path + "; a copy is in " +
			path + BackupSuffix + "; " + next
	}
	want := []string{
		note(written, "move what you need into the project section"),
		note(removed, "copy back what you still need"),
	}
	got := slices.Concat(wrote.Report().Warnings, took.Report().Warnings)
	if !slices.Equal(got, want) {
		t.Errorf("warnings = %q, want %q", got, want)
	}
}
