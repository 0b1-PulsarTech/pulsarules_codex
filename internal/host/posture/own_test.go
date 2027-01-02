package posture

import "testing"

func TestReader_Own(t *testing.T) {
	t.Parallel()

	testCases := []blockedCase{
		{
			name:   "a claude file of yours",
			files:  map[string]string{".claude/rules/pulsarules-posture.md": "mine\n"},
			want:   []string{"claude blocked"},
			detail: "yours",
		},
		{
			name:   "a claude file that is a link",
			files:  map[string]string{".claude/rules/pulsarules-posture.md": "-> ../../gone.md"},
			want:   []string{"claude blocked"},
			detail: "link",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			checkBlocked(t, testCase)
		})
	}
}

func TestRemoval_Own(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		files map[string]string
	}{
		{name: "an empty home", files: map[string]string{}},
		{
			name:  "rules of yours beside ours",
			files: map[string]string{".claude/rules/mine.md": "a\n"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := checkRoundTrip(t, testCase.files); !sameTree(got, testCase.files) {
				t.Errorf("tree = %q, want %q", got, testCase.files)
			}
		})
	}
}
