package loopguard

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFailure_Fingerprint(t *testing.T) {
	t.Parallel()

	base := Failure{Tool: "Bash", Input: "go test ./...", Error: "Exit code 1\nFAIL pkg 0.12s"}
	testCases := []struct {
		name  string
		other Failure
		same  bool
	}{
		{name: "identical", other: base, same: true},
		{
			name: "timings and counters differ",
			other: Failure{
				Tool:  "Bash",
				Input: "go test ./...",
				Error: "Exit code 1\nFAIL pkg 3.4s",
			},
			same: true,
		},
		{
			name: "colour codes and spacing differ",
			other: Failure{
				Tool:  "Bash",
				Input: "go  test\t./...",
				Error: "Exit code 1\n\x1b[31mFAIL\x1b[0m   pkg 0.12s",
			},
			same: true,
		},
		{
			name:  "another command",
			other: Failure{Tool: "Bash", Input: "go vet ./...", Error: base.Error},
		},
		{
			name: "another error",
			other: Failure{
				Tool:  "Bash",
				Input: base.Input,
				Error: "Exit code 2\npermission denied",
			},
		},
		{
			name:  "another tool",
			other: Failure{Tool: "Read", Input: base.Input, Error: base.Error},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := base.Fingerprint() == testCase.other.Fingerprint()
			if got != testCase.same {
				t.Fatalf("same = %v, want %v", got, testCase.same)
			}
		})
	}
}

func TestFailure_FingerprintKeepsDistinctFailures(t *testing.T) {
	t.Parallel()

	prefix := strings.Repeat("compile output line\n", 60)
	testCases := []struct {
		name  string
		left  string
		same  bool
		right string
	}{
		{
			name:  "shared long prefix",
			left:  prefix + "undefined: alpha",
			right: prefix + "undefined: beta",
		},
		{name: "single digits differ", left: "want 1", right: "want 2"},
		{name: "long ids collapse", left: "pid 12345 died", right: "pid 98765 died", same: true},
		{name: "durations collapse", left: "took 12ms", right: "took 340ms", same: true},
		{
			name:  "clock times collapse",
			left:  "at 10:01:02 boom",
			right: "at 11:22:33 boom",
			same:  true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			left := Failure{Tool: "Bash", Input: "x", Error: testCase.left}
			right := Failure{Tool: "Bash", Input: "x", Error: testCase.right}
			if got := left.Fingerprint() == right.Fingerprint(); got != testCase.same {
				t.Fatalf("same = %v, want %v", got, testCase.same)
			}
		})
	}
}

func TestFailure_LabelKeepsRunes(t *testing.T) {
	t.Parallel()

	got := Failure{Tool: "Bash", Input: "x" + strings.Repeat("\u00e9", 60)}.Label()
	if !utf8.ValidString(got) {
		t.Fatalf("Label() = %q, want valid UTF-8", got)
	}
}

func TestFailure_Label(t *testing.T) {
	t.Parallel()

	long := Failure{Tool: "Bash", Input: "echo   one\ntwo " + strings.Repeat("x", 100)}
	got := long.Label()
	want := "Bash: echo one two " + strings.Repeat("x", 67) + "..."
	if got != want {
		t.Fatalf("Label() = %q, want %q", got, want)
	}
	if bare := (Failure{Tool: "Edit"}).Label(); bare != "Edit" {
		t.Fatalf("Label() = %q, want Edit", bare)
	}
}
