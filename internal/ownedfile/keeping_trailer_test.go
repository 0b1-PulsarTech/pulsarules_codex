package ownedfile

import "testing"

func trailerKeeping() Keeping {
	keep := testKeeping()
	keep.Region, keep.Retired, keep.Adopt = Region{}, nil, nil
	keep.Trailer = PostureRegion()
	return keep
}

func TestWriteKeeping_Trailer(t *testing.T) {
	t.Parallel()

	block := string(PostureRegion().Block([]byte("posture\n")))
	oldPage := string(Stamp([]byte(testHead + "old\n")))
	newPage := string(Stamp([]byte(testHead + "new\n")))
	broken := PostureRegion().Begin + "\n"
	testCases := []keptCase{
		{name: "a user file is left", seed: "mine\n\n" + block, want: "mine\n\n" + block},
		{
			name:        "our page keeps the block with no backup",
			seed:        oldPage + "\n" + block,
			want:        newPage + "\n" + block,
			wantOutcome: written,
		},
		{
			name:        "the block alone takes the page",
			seed:        block,
			want:        newPage + "\n" + block,
			wantOutcome: written,
		},
		{
			name:        "an edited page is copied and keeps the block",
			seed:        oldPage + "mine\n\n" + block,
			want:        newPage + "\n" + block,
			wantBackup:  oldPage + "mine\n\n" + block,
			wantOutcome: written,
		},
		{
			name:    "broken markers in our page stop the write",
			seed:    oldPage + broken,
			want:    oldPage + broken,
			wantErr: ErrBrokenTrailer,
		},
		{name: "broken markers in a user file are theirs", seed: broken, want: broken},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := keptFile(t, testCase.seed)
			outcome, _, err := WriteKeeping(path, []byte(testHead+"new\n"), trailerKeeping())
			checkKept(t, path, testCase, outcome, err)
		})
	}
}

func TestRemoveKeeping_Trailer(t *testing.T) {
	t.Parallel()

	block := string(PostureRegion().Block([]byte("posture\n")))
	page := string(Stamp([]byte(testHead + "page\n")))
	testCases := []keptCase{
		{name: "only the block stays", seed: page + "\n" + block, want: block},
		{name: "a user file is left", seed: "mine\n\n" + block, want: "mine\n\n" + block},
		{name: "our page alone goes", seed: page, wantOutcome: Removed},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			path := keptFile(t, testCase.seed)
			outcome, _, err := RemoveKeeping(path, trailerKeeping())
			checkKept(t, path, testCase, outcome, err)
		})
	}
}
