package ownedfile

import (
	"strings"
	"testing"
)

func TestRemoveKeeping(t *testing.T) {
	t.Parallel()

	alone := testBegin + "\nmine\n" + testEnd + "\n"
	edited := stamped("mine\n") + "extra\n"
	editedSeed := stamped(testSeed) + "extra\n"
	legacy := string(Stamp([]byte(testHead+"old\n"))) + "extra\n"
	noEnd := testHead + testBegin + "\n"
	testCases := []keptCase{
		{name: "an absent file is left alone", wantOutcome: Kept},
		{
			name:        "the seed section goes with the file",
			seed:        stamped(testSeed),
			wantOutcome: Removed,
		},
		{
			name:        "the seed section in crlf goes with the file",
			seed:        stamped(strings.ReplaceAll(testSeed, "\n", "\r\n")),
			wantOutcome: Removed,
		},
		{name: "a blank section goes with the file", seed: stamped("\n"), wantOutcome: Removed},
		{
			name:        "own text stays between the markers",
			seed:        stamped("mine\n"),
			want:        alone,
			wantOutcome: Trimmed,
		},
		{
			name:        "outside edits are backed up and own text stays",
			seed:        edited,
			want:        alone,
			wantBackup:  edited,
			wantOutcome: Trimmed,
		},
		{
			name:        "outside edits of a seed file are backed up",
			seed:        editedSeed,
			wantBackup:  editedSeed,
			wantOutcome: Removed,
		},
		{
			name:        "an edited old file is backed up",
			seed:        legacy,
			wantBackup:  legacy,
			wantOutcome: Removed,
		},
		{name: "a user file is kept", seed: "# my own\n", want: "# my own\n", wantOutcome: Kept},
		{
			name:        "a file holding only the section is kept",
			seed:        alone,
			want:        alone,
			wantOutcome: Kept,
		},
		{
			name:        "a broken section is kept",
			seed:        noEnd,
			want:        noEnd,
			wantOutcome: Kept,
			wantErr:     ErrBrokenRegion,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := keptFile(t, testCase.seed)
			outcome, _, err := RemoveKeeping(path, testKeeping())
			checkKept(t, path, testCase, outcome, err)
		})
	}
}

func TestRemoveKeeping_ThenInstallGivesTheTextBack(t *testing.T) {
	t.Parallel()

	path := keptFile(t, stamped("mine\n"))
	if _, _, err := RemoveKeeping(path, testKeeping()); err != nil {
		t.Fatalf("RemoveKeeping: %v", err)
	}
	if _, _, err := WriteKeeping(path, []byte(testPage()), testKeeping()); err != nil {
		t.Fatalf("WriteKeeping: %v", err)
	}
	if got := contentOf(t, path); got != stamped("mine\n") {
		t.Errorf("file = %q, want the text back", got)
	}
}
